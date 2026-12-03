package dev.eugenlinde.activitytracker.applehealth;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import dev.eugenlinde.activitytracker.TestcontainersConfiguration;
import dev.eugenlinde.activitytracker.applehealth.model.AppleHealthConnection;
import dev.eugenlinde.activitytracker.user.model.User;
import java.time.Instant;
import org.hibernate.exception.ConstraintViolationException;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.data.jpa.test.autoconfigure.DataJpaTest;
import org.springframework.boot.jpa.test.autoconfigure.TestEntityManager;
import org.springframework.context.annotation.Import;
import org.springframework.test.context.ActiveProfiles;

@DataJpaTest
@Import(TestcontainersConfiguration.class)
@ActiveProfiles("test")
class AppleHealthConnectionRepositoryTest {
    private static final Instant CREATED = Instant.parse("2026-11-30T09:00:00Z");

    @Autowired
    private TestEntityManager entityManager;

    @Autowired
    private AppleHealthConnectionRepository connectionRepository;

    private User owner;
    private User stranger;

    @BeforeEach
    void setUp() {
        owner = persistUser("health-owner@example.com");
        stranger = persistUser("health-stranger@example.com");
    }

    @Test
    void findByUserId_returnsTheUsersConnectionWithoutALastSync() {
        persistConnection(owner, "hash-1");
        entityManager.clear();

        AppleHealthConnection found =
                connectionRepository.findByUserId(owner.getId()).orElseThrow();

        assertEquals("hash-1", found.getTokenHash());
        assertEquals(CREATED, found.getTokenCreatedAt());
        assertNull(found.getLastSyncAt());
        assertNull(found.getLastWeightsSaved());
        assertNull(found.getLastBodyFatSkipped());
    }

    @Test
    void findByUserId_whenOnlyAnotherUserHasAToken_returnsEmpty() {
        persistConnection(stranger, "hash-2");

        assertTrue(connectionRepository.findByUserId(owner.getId()).isEmpty());
    }

    @Test
    void findByTokenHash_findsTheOwnerOfThatHashOnly() {
        persistConnection(owner, "hash-1");
        persistConnection(stranger, "hash-2");
        entityManager.clear();

        assertEquals(
                stranger.getId(),
                connectionRepository
                        .findByTokenHash("hash-2")
                        .orElseThrow()
                        .getUser()
                        .getId());
        assertTrue(connectionRepository.findByTokenHash("hash-3").isEmpty());
    }

    @Test
    void lastSync_isStoredWithAllSixCounts() {
        AppleHealthConnection connection = persistConnection(owner, "hash-1");
        Instant at = Instant.parse("2026-11-30T10:00:00Z");
        connection.setLastSyncAt(at);
        connection.setLastWeightsSaved(1);
        connection.setLastWeightsUnchanged(2);
        connection.setLastWeightsSkipped(3);
        connection.setLastBodyFatSaved(4);
        connection.setLastBodyFatUnchanged(5);
        connection.setLastBodyFatSkipped(6);
        entityManager.flush();
        entityManager.clear();

        AppleHealthConnection found =
                connectionRepository.findByUserId(owner.getId()).orElseThrow();

        assertEquals(at, found.getLastSyncAt());
        assertEquals(1, found.getLastWeightsSaved());
        assertEquals(2, found.getLastWeightsUnchanged());
        assertEquals(3, found.getLastWeightsSkipped());
        assertEquals(4, found.getLastBodyFatSaved());
        assertEquals(5, found.getLastBodyFatUnchanged());
        assertEquals(6, found.getLastBodyFatSkipped());
    }

    @Test
    void secondConnectionForTheSameUser_isRejectedByTheDatabase() {
        persistConnection(owner, "hash-1");

        assertThrows(ConstraintViolationException.class, () -> persistConnection(owner, "hash-2"));
    }

    @Test
    void sameTokenHashForTwoUsers_isRejectedByTheDatabase() {
        persistConnection(owner, "hash-1");

        assertThrows(ConstraintViolationException.class, () -> persistConnection(stranger, "hash-1"));
    }

    private User persistUser(String email) {
        User user = new User();
        user.setEmail(email);
        user.setFirstName("First");
        user.setLastName("Last");
        user.setPassword("hash");
        user.setEnabled(true);
        return entityManager.persist(user);
    }

    private AppleHealthConnection persistConnection(User user, String tokenHash) {
        AppleHealthConnection connection = new AppleHealthConnection();
        connection.setUser(user);
        connection.setTokenHash(tokenHash);
        connection.setTokenCreatedAt(CREATED);
        return entityManager.persistAndFlush(connection);
    }
}
