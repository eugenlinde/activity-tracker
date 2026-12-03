package dev.eugenlinde.activitytracker.bodyfat.service;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.verifyNoInteractions;
import static org.mockito.Mockito.when;

import dev.eugenlinde.activitytracker.bodyfat.BodyFatEntryRepository;
import dev.eugenlinde.activitytracker.bodyfat.dto.BodyFatResponse;
import dev.eugenlinde.activitytracker.bodyfat.model.BodyFatEntry;
import dev.eugenlinde.activitytracker.common.EntryDatePolicy;
import dev.eugenlinde.activitytracker.common.EntrySource;
import dev.eugenlinde.activitytracker.common.exception.BodyFatEntryNotFoundException;
import dev.eugenlinde.activitytracker.common.exception.InvalidEntryDateException;
import dev.eugenlinde.activitytracker.user.UserRepository;
import dev.eugenlinde.activitytracker.user.model.User;
import java.math.BigDecimal;
import java.time.Clock;
import java.time.Instant;
import java.time.LocalDate;
import java.time.ZoneOffset;
import java.util.List;
import java.util.Optional;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.mockito.ArgumentCaptor;

class BodyFatServiceTest {
    private static final LocalDate TODAY = LocalDate.parse("2026-11-30");

    private final Long userId = 7L;
    private final BodyFatEntryRepository bodyFatEntryRepository = mock(BodyFatEntryRepository.class);
    private final UserRepository userRepository = mock(UserRepository.class);
    private final EntryDatePolicy entryDatePolicy =
            new EntryDatePolicy(Clock.fixed(Instant.parse("2026-11-30T10:00:00Z"), ZoneOffset.UTC));
    private BodyFatService bodyFatService;

    @BeforeEach
    void setUp() {
        bodyFatService = new BodyFatService(bodyFatEntryRepository, userRepository, entryDatePolicy);
        when(bodyFatEntryRepository.saveAndFlush(any(BodyFatEntry.class))).thenAnswer(call -> call.getArgument(0));
    }

    @Test
    void upsert_whenNoEntryForThatDate_createsAManualOneForTheUser() {
        User user = new User();
        when(bodyFatEntryRepository.findByUserIdAndEntryDate(userId, TODAY)).thenReturn(Optional.empty());
        when(userRepository.getReferenceById(userId)).thenReturn(user);

        BodyFatResponse response = bodyFatService.upsert(userId, TODAY, new BigDecimal("17.9"));

        ArgumentCaptor<BodyFatEntry> saved = ArgumentCaptor.forClass(BodyFatEntry.class);
        verify(bodyFatEntryRepository).saveAndFlush(saved.capture());
        assertSame(user, saved.getValue().getUser());
        assertEquals(TODAY, saved.getValue().getEntryDate());
        assertEquals(EntrySource.MANUAL, saved.getValue().getSource());
        assertEquals(new BodyFatResponse(TODAY, new BigDecimal("17.9")), response);
    }

    @Test
    void upsert_whenEntryExists_replacesTheValueOnTheSameEntry() {
        BodyFatEntry existing = entry(TODAY, "18.5");
        when(bodyFatEntryRepository.findByUserIdAndEntryDate(userId, TODAY)).thenReturn(Optional.of(existing));

        BodyFatResponse response = bodyFatService.upsert(userId, TODAY, new BigDecimal("17.9"));

        verify(bodyFatEntryRepository).saveAndFlush(existing);
        assertEquals(new BigDecimal("17.9"), response.bodyFatPercent());
        verifyNoInteractions(userRepository);
    }

    @Test
    void upsert_whenEntryCameFromAppleHealth_turnsItIntoAManualEntry() {
        BodyFatEntry synced = entry(TODAY, "18.5");
        synced.setSource(EntrySource.APPLE_HEALTH);
        when(bodyFatEntryRepository.findByUserIdAndEntryDate(userId, TODAY)).thenReturn(Optional.of(synced));

        bodyFatService.upsert(userId, TODAY, new BigDecimal("18.5"));

        assertEquals(EntrySource.MANUAL, synced.getSource());
    }

    @Test
    void upsert_whenDateIsTomorrow_isAccepted() {
        LocalDate tomorrow = TODAY.plusDays(1);
        when(bodyFatEntryRepository.findByUserIdAndEntryDate(userId, tomorrow)).thenReturn(Optional.empty());

        assertEquals(
                tomorrow,
                bodyFatService.upsert(userId, tomorrow, new BigDecimal("17.9")).date());
    }

    @Test
    void upsert_whenDateIsFurtherInTheFuture_isRejectedAndNothingIsSaved() {
        assertThrows(
                InvalidEntryDateException.class,
                () -> bodyFatService.upsert(userId, TODAY.plusDays(2), new BigDecimal("17.9")));

        verify(bodyFatEntryRepository, never()).saveAndFlush(any());
    }

    @Test
    void findAll_withoutRange_coversTheLastTwelveWeeks() {
        when(bodyFatEntryRepository.findAllByUserIdAndEntryDateBetweenOrderByEntryDateAsc(
                        userId, LocalDate.parse("2026-09-07"), LocalDate.parse("2026-12-01")))
                .thenReturn(List.of(entry(LocalDate.parse("2026-11-03"), "18.5"), entry(TODAY, "17.9")));

        assertEquals(
                List.of(
                        new BodyFatResponse(LocalDate.parse("2026-11-03"), new BigDecimal("18.5")),
                        new BodyFatResponse(TODAY, new BigDecimal("17.9"))),
                bodyFatService.findAll(userId, null, null));
    }

    @Test
    void findAll_withRange_passesItThrough() {
        LocalDate from = LocalDate.parse("2026-01-01");
        LocalDate to = LocalDate.parse("2026-01-31");
        when(bodyFatEntryRepository.findAllByUserIdAndEntryDateBetweenOrderByEntryDateAsc(userId, from, to))
                .thenReturn(List.of());

        assertEquals(List.of(), bodyFatService.findAll(userId, from, to));
    }

    @Test
    void find_whenEntryExists_returnsIt() {
        when(bodyFatEntryRepository.findByUserIdAndEntryDate(userId, TODAY))
                .thenReturn(Optional.of(entry(TODAY, "17.9")));

        assertEquals(new BodyFatResponse(TODAY, new BigDecimal("17.9")), bodyFatService.find(userId, TODAY));
    }

    @Test
    void find_whenNoEntryForThatDate_throwsNotFound() {
        when(bodyFatEntryRepository.findByUserIdAndEntryDate(userId, TODAY)).thenReturn(Optional.empty());

        assertThrows(BodyFatEntryNotFoundException.class, () -> bodyFatService.find(userId, TODAY));
    }

    @Test
    void delete_whenEntryExists_deletesIt() {
        BodyFatEntry existing = entry(TODAY, "17.9");
        when(bodyFatEntryRepository.findByUserIdAndEntryDate(userId, TODAY)).thenReturn(Optional.of(existing));

        bodyFatService.delete(userId, TODAY);

        verify(bodyFatEntryRepository).delete(existing);
    }

    @Test
    void delete_whenNoEntryForThatDate_throwsNotFound() {
        when(bodyFatEntryRepository.findByUserIdAndEntryDate(userId, TODAY)).thenReturn(Optional.empty());

        assertThrows(BodyFatEntryNotFoundException.class, () -> bodyFatService.delete(userId, TODAY));

        verify(bodyFatEntryRepository, never()).delete(any());
    }

    @Test
    void saveFromAppleHealth_whenNoEntry_createsOneMarkedAsAppleHealth() {
        User user = new User();
        when(bodyFatEntryRepository.findByUserIdAndEntryDate(userId, TODAY)).thenReturn(Optional.empty());
        when(userRepository.getReferenceById(userId)).thenReturn(user);

        boolean changed = bodyFatService.saveFromAppleHealth(userId, TODAY, new BigDecimal("17.9"));

        ArgumentCaptor<BodyFatEntry> saved = ArgumentCaptor.forClass(BodyFatEntry.class);
        verify(bodyFatEntryRepository).saveAndFlush(saved.capture());
        assertTrue(changed);
        assertEquals(EntrySource.APPLE_HEALTH, saved.getValue().getSource());
        assertEquals(new BigDecimal("17.9"), saved.getValue().getBodyFatPercent());
    }

    @Test
    void saveFromAppleHealth_whenEntryIsManual_leavesItUntouched() {
        BodyFatEntry manual = entry(TODAY, "18.5");
        when(bodyFatEntryRepository.findByUserIdAndEntryDate(userId, TODAY)).thenReturn(Optional.of(manual));

        boolean changed = bodyFatService.saveFromAppleHealth(userId, TODAY, new BigDecimal("17.9"));

        assertFalse(changed);
        assertEquals(new BigDecimal("18.5"), manual.getBodyFatPercent());
        verify(bodyFatEntryRepository, never()).saveAndFlush(any());
    }

    @Test
    void saveFromAppleHealth_whenEntryIsFromAppleHealthWithAnotherValue_refreshesIt() {
        BodyFatEntry synced = entry(TODAY, "18.5");
        synced.setSource(EntrySource.APPLE_HEALTH);
        when(bodyFatEntryRepository.findByUserIdAndEntryDate(userId, TODAY)).thenReturn(Optional.of(synced));

        boolean changed = bodyFatService.saveFromAppleHealth(userId, TODAY, new BigDecimal("17.9"));

        assertTrue(changed);
        assertEquals(new BigDecimal("17.9"), synced.getBodyFatPercent());
        verify(bodyFatEntryRepository).saveAndFlush(synced);
    }

    @Test
    void saveFromAppleHealth_whenEntryIsFromAppleHealthWithTheSameValue_reportsNoChange() {
        BodyFatEntry synced = entry(TODAY, "17.9");
        synced.setSource(EntrySource.APPLE_HEALTH);
        when(bodyFatEntryRepository.findByUserIdAndEntryDate(userId, TODAY)).thenReturn(Optional.of(synced));

        boolean changed = bodyFatService.saveFromAppleHealth(userId, TODAY, new BigDecimal("17.90"));

        assertFalse(changed);
        verify(bodyFatEntryRepository, never()).saveAndFlush(any());
    }

    private BodyFatEntry entry(LocalDate date, String percent) {
        BodyFatEntry entry = new BodyFatEntry();
        entry.setEntryDate(date);
        entry.setBodyFatPercent(new BigDecimal(percent));
        return entry;
    }
}
