package dev.eugenlinde.activitytracker.applehealth.service;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotEquals;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyString;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.when;

import dev.eugenlinde.activitytracker.applehealth.AppleHealthConnectionRepository;
import dev.eugenlinde.activitytracker.applehealth.dto.AppleHealthStatusResponse;
import dev.eugenlinde.activitytracker.applehealth.dto.AppleHealthTokenResponse;
import dev.eugenlinde.activitytracker.applehealth.dto.SyncCounts;
import dev.eugenlinde.activitytracker.applehealth.model.AppleHealthConnection;
import dev.eugenlinde.activitytracker.common.exception.InvalidSyncTokenException;
import dev.eugenlinde.activitytracker.common.exception.SyncTokenNotFoundException;
import dev.eugenlinde.activitytracker.user.UserRepository;
import dev.eugenlinde.activitytracker.user.model.User;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.time.Clock;
import java.time.Instant;
import java.time.ZoneOffset;
import java.util.HexFormat;
import java.util.Optional;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.ValueSource;
import org.springframework.test.util.ReflectionTestUtils;

class AppleHealthTokenServiceTest {
    private static final Long USER_ID = 7L;
    private static final Instant NOW = Instant.parse("2026-11-30T10:00:00Z");

    private final AppleHealthConnectionRepository connectionRepository = mock(AppleHealthConnectionRepository.class);
    private final UserRepository userRepository = mock(UserRepository.class);
    private AppleHealthConnection stored;
    private AppleHealthTokenService tokenService;

    @BeforeEach
    void setUp() {
        User user = new User();
        ReflectionTestUtils.setField(user, "id", USER_ID);
        when(userRepository.getReferenceById(USER_ID)).thenReturn(user);
        when(connectionRepository.findByUserId(USER_ID)).thenAnswer(call -> Optional.ofNullable(stored));
        when(connectionRepository.findByTokenHash(anyString()))
                .thenAnswer(call -> stored != null && stored.getTokenHash().equals(call.getArgument(0))
                        ? Optional.of(stored)
                        : Optional.empty());
        when(connectionRepository.saveAndFlush(any(AppleHealthConnection.class)))
                .thenAnswer(call -> {
                    stored = call.getArgument(0);
                    return stored;
                });
        tokenService =
                new AppleHealthTokenService(connectionRepository, userRepository, Clock.fixed(NOW, ZoneOffset.UTC));
    }

    private static String sha256(String text) throws Exception {
        return HexFormat.of()
                .formatHex(MessageDigest.getInstance("SHA-256").digest(text.getBytes(StandardCharsets.UTF_8)));
    }

    @Test
    void status_withoutAToken_saysSo() {
        AppleHealthStatusResponse status = tokenService.status(USER_ID);

        assertFalse(status.tokenExists());
        assertNull(status.tokenCreatedAt());
        assertNull(status.lastSync());
    }

    @Test
    void createOrReplace_storesOnlyTheHashOfTheToken() throws Exception {
        AppleHealthTokenResponse response = tokenService.createOrReplace(USER_ID);

        assertNotNull(response.token());
        assertTrue(response.token().length() >= 43);
        assertTrue(response.token().matches("[A-Za-z0-9_-]+"));
        assertEquals(sha256(response.token()), stored.getTokenHash());
        assertNotEquals(response.token(), stored.getTokenHash());
        assertEquals(NOW, stored.getTokenCreatedAt());
        assertTrue(response.status().tokenExists());
        assertNull(response.status().lastSync());
    }

    @Test
    void createOrReplace_twice_givesDifferentTokens() {
        String first = tokenService.createOrReplace(USER_ID).token();
        String second = tokenService.createOrReplace(USER_ID).token();

        assertNotEquals(first, second);
    }

    @Test
    void createOrReplace_whenATokenExists_changesTheHashAndKeepsTheLastSync() {
        String first = tokenService.createOrReplace(USER_ID).token();
        String firstHash = stored.getTokenHash();
        Instant syncedAt = Instant.parse("2026-11-29T08:00:00Z");
        tokenService.recordSync(USER_ID, syncedAt, new SyncCounts(1, 2, 3), new SyncCounts(4, 5, 6));

        AppleHealthTokenResponse replaced = tokenService.createOrReplace(USER_ID);

        assertNotEquals(firstHash, stored.getTokenHash());
        assertEquals(syncedAt, replaced.status().lastSync().at());
        assertEquals(new SyncCounts(1, 2, 3), replaced.status().lastSync().weights());
        assertEquals(new SyncCounts(4, 5, 6), replaced.status().lastSync().bodyFat());
        assertThrows(InvalidSyncTokenException.class, () -> tokenService.requireUserId("Bearer " + first));
        assertEquals(USER_ID, tokenService.requireUserId("Bearer " + replaced.token()));
    }

    @Test
    void remove_deletesTheConnection_andASecondRemoveIsNotFound() {
        tokenService.createOrReplace(USER_ID);
        AppleHealthConnection connection = stored;

        tokenService.remove(USER_ID);

        org.mockito.Mockito.verify(connectionRepository).delete(connection);
        stored = null;
        assertThrows(SyncTokenNotFoundException.class, () -> tokenService.remove(USER_ID));
    }

    @Test
    void recordSync_storesTheTimeAndTheSixCounts() {
        tokenService.createOrReplace(USER_ID);

        tokenService.recordSync(USER_ID, NOW, new SyncCounts(1, 2, 3), new SyncCounts(4, 5, 6));

        assertEquals(NOW, stored.getLastSyncAt());
        assertEquals(1, stored.getLastWeightsSaved());
        assertEquals(2, stored.getLastWeightsUnchanged());
        assertEquals(3, stored.getLastWeightsSkipped());
        assertEquals(4, stored.getLastBodyFatSaved());
        assertEquals(5, stored.getLastBodyFatUnchanged());
        assertEquals(6, stored.getLastBodyFatSkipped());
    }

    @Test
    void requireUserId_withTheRightToken_returnsTheOwner() {
        String token = tokenService.createOrReplace(USER_ID).token();

        assertEquals(USER_ID, tokenService.requireUserId("Bearer " + token));
    }

    @Test
    void requireUserId_acceptsTheSchemeWordInAnyCase() {
        String token = tokenService.createOrReplace(USER_ID).token();

        assertEquals(USER_ID, tokenService.requireUserId("bearer " + token));
        assertEquals(USER_ID, tokenService.requireUserId("BEARER " + token));
    }

    @Test
    void requireUserId_withoutAHeader_isRejected() {
        assertThrows(InvalidSyncTokenException.class, () -> tokenService.requireUserId(null));
    }

    @Test
    void requireUserId_withAnotherScheme_isRejected() {
        String token = tokenService.createOrReplace(USER_ID).token();

        assertThrows(InvalidSyncTokenException.class, () -> tokenService.requireUserId("Basic " + token));
        assertThrows(InvalidSyncTokenException.class, () -> tokenService.requireUserId(token));
    }

    @ParameterizedTest
    @ValueSource(strings = {"Bearer", "Bearer ", "Bearer    ", "", "Bearertoken"})
    void requireUserId_withNoTokenAfterTheScheme_isRejected(String header) {
        tokenService.createOrReplace(USER_ID);

        assertThrows(InvalidSyncTokenException.class, () -> tokenService.requireUserId(header));
    }

    @Test
    void requireUserId_withAnUnknownToken_isRejected() {
        tokenService.createOrReplace(USER_ID);

        assertThrows(InvalidSyncTokenException.class, () -> tokenService.requireUserId("Bearer not-the-token"));
    }
}
