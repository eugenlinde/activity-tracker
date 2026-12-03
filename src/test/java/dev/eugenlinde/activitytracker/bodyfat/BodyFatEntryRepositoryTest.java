package dev.eugenlinde.activitytracker.bodyfat;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import dev.eugenlinde.activitytracker.TestcontainersConfiguration;
import dev.eugenlinde.activitytracker.bodyfat.model.BodyFatEntry;
import dev.eugenlinde.activitytracker.common.EntrySource;
import dev.eugenlinde.activitytracker.user.model.User;
import java.math.BigDecimal;
import java.time.LocalDate;
import java.util.List;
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
class BodyFatEntryRepositoryTest {
    @Autowired
    private TestEntityManager entityManager;

    @Autowired
    private BodyFatEntryRepository bodyFatEntryRepository;

    private User owner;
    private User stranger;

    @BeforeEach
    void setUp() {
        owner = persistUser("body-fat-owner@example.com");
        stranger = persistUser("body-fat-stranger@example.com");
    }

    @Test
    void rangeQuery_returnsOnlyThatUsersEntriesInRangeOldestFirst() {
        persistEntry(owner, "2026-11-10", "17.5");
        persistEntry(owner, "2026-11-03", "18.0");
        persistEntry(owner, "2026-08-01", "19.2");
        persistEntry(stranger, "2026-11-05", "25.0");

        List<BodyFatEntry> entries = bodyFatEntryRepository.findAllByUserIdAndEntryDateBetweenOrderByEntryDateAsc(
                owner.getId(), LocalDate.parse("2026-11-01"), LocalDate.parse("2026-11-30"));

        assertEquals(
                List.of(LocalDate.parse("2026-11-03"), LocalDate.parse("2026-11-10")),
                entries.stream().map(BodyFatEntry::getEntryDate).toList());
    }

    @Test
    void findByUserIdAndEntryDate_whenEntryBelongsToAnotherUser_returnsEmpty() {
        persistEntry(stranger, "2026-11-05", "25.0");

        assertTrue(bodyFatEntryRepository
                .findByUserIdAndEntryDate(owner.getId(), LocalDate.parse("2026-11-05"))
                .isEmpty());
    }

    @Test
    void findByUserIdAndEntryDate_returnsTheValueWithOneDecimalAndTheDefaultSource() {
        persistEntry(owner, "2026-11-05", "17.9");
        entityManager.clear();

        BodyFatEntry entry = bodyFatEntryRepository
                .findByUserIdAndEntryDate(owner.getId(), LocalDate.parse("2026-11-05"))
                .orElseThrow();

        assertEquals(0, new BigDecimal("17.9").compareTo(entry.getBodyFatPercent()));
        assertEquals(EntrySource.MANUAL, entry.getSource());
        assertNotNull(entry.getCreatedAt());
        assertNotNull(entry.getUpdatedAt());
    }

    @Test
    void source_isStored() {
        BodyFatEntry entry = persistEntry(owner, "2026-11-05", "17.9");
        entry.setSource(EntrySource.APPLE_HEALTH);
        entityManager.flush();
        entityManager.clear();

        BodyFatEntry found = bodyFatEntryRepository
                .findByUserIdAndEntryDate(owner.getId(), LocalDate.parse("2026-11-05"))
                .orElseThrow();

        assertEquals(EntrySource.APPLE_HEALTH, found.getSource());
    }

    @Test
    void secondEntryForSameUserAndDate_isRejectedByTheDatabase() {
        persistEntry(owner, "2026-11-05", "17.9");

        assertThrows(ConstraintViolationException.class, () -> persistEntry(owner, "2026-11-05", "18.1"));
    }

    @Test
    void sameDateForDifferentUsers_isAllowed() {
        persistEntry(owner, "2026-11-05", "17.9");
        persistEntry(stranger, "2026-11-05", "25.0");

        assertTrue(bodyFatEntryRepository
                .findByUserIdAndEntryDate(stranger.getId(), LocalDate.parse("2026-11-05"))
                .isPresent());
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

    private BodyFatEntry persistEntry(User user, String date, String percent) {
        BodyFatEntry entry = new BodyFatEntry();
        entry.setUser(user);
        entry.setEntryDate(LocalDate.parse(date));
        entry.setBodyFatPercent(new BigDecimal(percent));
        return entityManager.persistAndFlush(entry);
    }
}
