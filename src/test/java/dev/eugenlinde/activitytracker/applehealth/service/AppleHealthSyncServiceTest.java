package dev.eugenlinde.activitytracker.applehealth.service;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyLong;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.times;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.verifyNoInteractions;
import static org.mockito.Mockito.when;

import dev.eugenlinde.activitytracker.applehealth.dto.AppleHealthSyncResponse;
import dev.eugenlinde.activitytracker.applehealth.dto.SyncCounts;
import dev.eugenlinde.activitytracker.bodyfat.service.BodyFatService;
import dev.eugenlinde.activitytracker.common.EntryDatePolicy;
import dev.eugenlinde.activitytracker.common.exception.InvalidSyncBodyException;
import dev.eugenlinde.activitytracker.common.exception.InvalidSyncTokenException;
import dev.eugenlinde.activitytracker.weight.service.WeightService;
import java.math.BigDecimal;
import java.time.Clock;
import java.time.Instant;
import java.time.LocalDate;
import java.time.ZoneOffset;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.ValueSource;
import tools.jackson.databind.json.JsonMapper;

class AppleHealthSyncServiceTest {
    private static final Long USER_ID = 7L;
    private static final String HEADER = "Bearer token";
    private static final Instant NOW = Instant.parse("2026-11-30T10:00:00Z");

    private final AppleHealthTokenService tokenService = mock(AppleHealthTokenService.class);
    private final WeightService weightService = mock(WeightService.class);
    private final BodyFatService bodyFatService = mock(BodyFatService.class);
    private AppleHealthSyncService syncService;

    @BeforeEach
    void setUp() {
        Clock clock = Clock.fixed(NOW, ZoneOffset.UTC);
        syncService = new AppleHealthSyncService(
                tokenService,
                weightService,
                bodyFatService,
                new EntryDatePolicy(clock),
                JsonMapper.builder().build(),
                clock);
        when(tokenService.requireUserId(HEADER)).thenReturn(USER_ID);
        when(weightService.saveFromAppleHealth(anyLong(), any(), any())).thenReturn(true);
        when(bodyFatService.saveFromAppleHealth(anyLong(), any(), any())).thenReturn(true);
    }

    private static String weights(String... entries) {
        return "{\"weights\":[" + String.join(",", entries) + "]}";
    }

    private static String bodyFat(String... entries) {
        return "{\"bodyFat\":[" + String.join(",", entries) + "]}";
    }

    private static String entry(String date, String value) {
        return "{\"date\":\"" + date + "\",\"value\":" + value + "}";
    }

    @Test
    void sync_checksTheTokenBeforeTheBody() {
        when(tokenService.requireUserId("Bearer wrong")).thenThrow(new InvalidSyncTokenException());

        assertThrows(InvalidSyncTokenException.class, () -> syncService.sync("Bearer wrong", "not json"));

        verifyNoInteractions(weightService, bodyFatService);
    }

    @ParameterizedTest
    @ValueSource(
            strings = {
                "",
                "   ",
                "not json",
                "[]",
                "\"text\"",
                "42",
                "null",
                "{\"weights\":{}}",
                "{\"weights\":\"x\"}",
                "{\"bodyFat\":5}",
                "{\"weights\":[],\"bodyFat\":true}"
            })
    void sync_withUnreadableBody_isRefusedWithAFixedMessageAndNothingIsSaved(String body) {
        InvalidSyncBodyException exception =
                assertThrows(InvalidSyncBodyException.class, () -> syncService.sync(HEADER, body));

        assertEquals("Sync body is not readable", exception.getMessage());
        verifyNoInteractions(weightService, bodyFatService);
        verify(tokenService, never()).recordSync(anyLong(), any(), any(), any());
    }

    @Test
    void sync_withNullBody_isRefused() {
        assertThrows(InvalidSyncBodyException.class, () -> syncService.sync(HEADER, null));
    }

    @Test
    void sync_withEmptyObject_isAValidSyncWithZeroCounts() {
        AppleHealthSyncResponse response = syncService.sync(HEADER, "{}");

        SyncCounts zero = new SyncCounts(0, 0, 0);
        assertEquals(new AppleHealthSyncResponse(zero, zero), response);
        verify(tokenService).recordSync(USER_ID, NOW, zero, zero);
    }

    @Test
    void sync_withNullLists_isTreatedAsEmpty() {
        AppleHealthSyncResponse response = syncService.sync(HEADER, "{\"weights\":null,\"bodyFat\":null}");

        assertEquals(new SyncCounts(0, 0, 0), response.weights());
    }

    @Test
    void sync_withExactlyTheLimit_isAccepted() {
        String[] entries = new String[1000];
        for (int index = 0; index < entries.length; index++) {
            entries[index] = entry(LocalDate.parse("2024-01-01").plusDays(index).toString(), "80");
        }

        AppleHealthSyncResponse response = syncService.sync(HEADER, weights(entries));

        assertEquals(1000, response.weights().saved());
    }

    @Test
    void sync_withOneEntryOverTheLimit_isRefusedAndNothingIsSaved() {
        String[] entries = new String[1001];
        for (int index = 0; index < entries.length; index++) {
            entries[index] = entry("2026-01-01", "80");
        }

        InvalidSyncBodyException exception =
                assertThrows(InvalidSyncBodyException.class, () -> syncService.sync(HEADER, weights(entries)));

        assertEquals("A sync carries at most 1000 entries", exception.getMessage());
        verifyNoInteractions(weightService, bodyFatService);
        verify(tokenService, never()).recordSync(anyLong(), any(), any(), any());
    }

    @Test
    void sync_countsWeightsAndBodyFatTogetherAgainstTheLimit() {
        String[] weightEntries = new String[600];
        String[] bodyFatEntries = new String[401];
        for (int index = 0; index < weightEntries.length; index++) {
            weightEntries[index] = entry("2026-01-01", "80");
        }
        for (int index = 0; index < bodyFatEntries.length; index++) {
            bodyFatEntries[index] = entry("2026-01-01", "18");
        }
        String body = "{\"weights\":[" + String.join(",", weightEntries) + "],\"bodyFat\":["
                + String.join(",", bodyFatEntries) + "]}";

        assertThrows(InvalidSyncBodyException.class, () -> syncService.sync(HEADER, body));

        verifyNoInteractions(weightService, bodyFatService);
    }

    @Test
    void sync_bodyFatGivenAsFraction_isScaledToPercent() {
        syncService.sync(HEADER, bodyFat(entry("2026-11-20", "0.179")));

        verify(bodyFatService).saveFromAppleHealth(USER_ID, LocalDate.parse("2026-11-20"), new BigDecimal("17.9"));
    }

    @Test
    void sync_roundsHalfUpToOneDecimal() {
        syncService.sync(HEADER, bodyFat(entry("2026-11-20", "17.94"), entry("2026-11-21", "17.95")));

        verify(bodyFatService).saveFromAppleHealth(USER_ID, LocalDate.parse("2026-11-20"), new BigDecimal("17.9"));
        verify(bodyFatService).saveFromAppleHealth(USER_ID, LocalDate.parse("2026-11-21"), new BigDecimal("18.0"));
    }

    @ParameterizedTest
    @ValueSource(strings = {"2.9", "60.1", "0", "-1", "-17.9", "1", "1.5", "100"})
    void sync_bodyFatOutsideTheAllowedRange_isSkipped(String value) {
        AppleHealthSyncResponse response = syncService.sync(HEADER, bodyFat(entry("2026-11-20", value)));

        assertEquals(new SyncCounts(0, 0, 1), response.bodyFat());
        verifyNoInteractions(bodyFatService);
    }

    @ParameterizedTest
    @ValueSource(strings = {"3.0", "60.0", "0.03", "0.6"})
    void sync_bodyFatAtTheEdges_isSaved(String value) {
        AppleHealthSyncResponse response = syncService.sync(HEADER, bodyFat(entry("2026-11-20", value)));

        assertEquals(new SyncCounts(1, 0, 0), response.bodyFat());
    }

    @ParameterizedTest
    @ValueSource(strings = {"19.9", "400.1", "0", "-80"})
    void sync_weightOutsideTheAllowedRange_isSkipped(String value) {
        AppleHealthSyncResponse response = syncService.sync(HEADER, weights(entry("2026-11-20", value)));

        assertEquals(new SyncCounts(0, 0, 1), response.weights());
        verifyNoInteractions(weightService);
    }

    @ParameterizedTest
    @ValueSource(strings = {"20.0", "400.0"})
    void sync_weightAtTheEdges_isSaved(String value) {
        AppleHealthSyncResponse response = syncService.sync(HEADER, weights(entry("2026-11-20", value)));

        assertEquals(new SyncCounts(1, 0, 0), response.weights());
    }

    @Test
    void sync_acceptsValuesSentAsTextWithDotOrComma() {
        syncService.sync(HEADER, weights(entry("2026-11-20", "\"73.9\""), entry("2026-11-21", "\"73,9\"")));

        verify(weightService).saveFromAppleHealth(USER_ID, LocalDate.parse("2026-11-20"), new BigDecimal("73.9"));
        verify(weightService).saveFromAppleHealth(USER_ID, LocalDate.parse("2026-11-21"), new BigDecimal("73.9"));
    }

    @Test
    void sync_skipsEntriesItCannotRead_andSavesTheRest() {
        String body = weights(
                entry("2026-11-20", "80"),
                "{\"date\":\"yesterday\",\"value\":80}",
                "{\"date\":\"2026-11-21\"}",
                "{\"date\":\"2026-11-22\",\"value\":\"heavy\"}",
                "{\"date\":\"2026-11-22\",\"value\":\"1.2.3\"}",
                "{\"date\":\"2026-11-22\",\"value\":true}",
                "{\"date\":\"2026-11-22\",\"value\":null}",
                "{\"date\":20261122,\"value\":80}",
                "{\"date\":\"2026-13-40\",\"value\":80}",
                "{\"date\":\"2026-11\",\"value\":80}",
                "{\"date\":\"2026-11-22 08:00\",\"value\":80}",
                "\"text\"",
                "null",
                "[1]",
                "7");

        AppleHealthSyncResponse response = syncService.sync(HEADER, body);

        assertEquals(new SyncCounts(1, 0, 14), response.weights());
        verify(weightService, times(1)).saveFromAppleHealth(anyLong(), any(), any());
    }

    @Test
    void sync_takesTheDayAsWritten_withoutTimeZoneConversion() {
        syncService.sync(HEADER, weights(entry("2026-11-30T00:30:00+02:00", "80")));

        verify(weightService).saveFromAppleHealth(USER_ID, LocalDate.parse("2026-11-30"), new BigDecimal("80.0"));
    }

    @Test
    void sync_acceptsDateTimeWithoutOffsetAndBareDate() {
        syncService.sync(HEADER, weights(entry("2026-11-20T07:15:00", "80"), entry("2026-11-21", "81")));

        verify(weightService).saveFromAppleHealth(USER_ID, LocalDate.parse("2026-11-20"), new BigDecimal("80.0"));
        verify(weightService).saveFromAppleHealth(USER_ID, LocalDate.parse("2026-11-21"), new BigDecimal("81.0"));
    }

    @Test
    void sync_skipsFutureDays_butAcceptsTomorrow() {
        AppleHealthSyncResponse response =
                syncService.sync(HEADER, weights(entry("2026-12-01", "80"), entry("2026-12-02", "81")));

        assertEquals(new SyncCounts(1, 0, 1), response.weights());
        verify(weightService).saveFromAppleHealth(USER_ID, LocalDate.parse("2026-12-01"), new BigDecimal("80.0"));
        verify(weightService, never()).saveFromAppleHealth(eq(USER_ID), eq(LocalDate.parse("2026-12-02")), any());
    }

    @Test
    void sync_ofSeveralSamplesOnOneDay_keepsTheLatestAndCountsItOnce() {
        String body = weights(
                entry("2026-11-20T07:00:00+01:00", "80"),
                entry("2026-11-20T21:30:00+01:00", "81"),
                entry("2026-11-20T12:00:00+01:00", "82"));

        AppleHealthSyncResponse response = syncService.sync(HEADER, body);

        assertEquals(new SyncCounts(1, 0, 0), response.weights());
        verify(weightService, times(1)).saveFromAppleHealth(anyLong(), any(), any());
        verify(weightService).saveFromAppleHealth(USER_ID, LocalDate.parse("2026-11-20"), new BigDecimal("81.0"));
    }

    @Test
    void sync_ofSamplesWithTheSameTime_keepsTheLaterOneInTheList() {
        String body = weights(entry("2026-11-20T07:00:00+01:00", "80"), entry("2026-11-20T07:00:00+01:00", "81"));

        syncService.sync(HEADER, body);

        verify(weightService).saveFromAppleHealth(USER_ID, LocalDate.parse("2026-11-20"), new BigDecimal("81.0"));
    }

    @Test
    void sync_aBareDateCountsAsMidnight() {
        syncService.sync(HEADER, weights(entry("2026-11-20T00:00:01", "80"), entry("2026-11-20", "81")));

        verify(weightService).saveFromAppleHealth(USER_ID, LocalDate.parse("2026-11-20"), new BigDecimal("80.0"));
    }

    @Test
    void sync_countsUnchangedWhenTheServiceReportsNoChange_andRecordsWhatItAnswers() {
        when(weightService.saveFromAppleHealth(USER_ID, LocalDate.parse("2026-11-20"), new BigDecimal("80.0")))
                .thenReturn(false);
        when(bodyFatService.saveFromAppleHealth(USER_ID, LocalDate.parse("2026-11-20"), new BigDecimal("18.0")))
                .thenReturn(true);
        String body = "{\"weights\":[" + entry("2026-11-20", "80") + "," + entry("2026-11-21", "81")
                + ",{\"date\":\"x\",\"value\":1}],\"bodyFat\":[" + entry("2026-11-20", "18") + "]}";

        AppleHealthSyncResponse response = syncService.sync(HEADER, body);

        SyncCounts weightCounts = new SyncCounts(1, 1, 1);
        SyncCounts bodyFatCounts = new SyncCounts(1, 0, 0);
        assertEquals(new AppleHealthSyncResponse(weightCounts, bodyFatCounts), response);
        verify(tokenService).recordSync(USER_ID, NOW, weightCounts, bodyFatCounts);
    }
}
