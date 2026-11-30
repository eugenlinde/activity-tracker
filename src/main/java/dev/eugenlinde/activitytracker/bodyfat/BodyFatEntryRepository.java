package dev.eugenlinde.activitytracker.bodyfat;

import dev.eugenlinde.activitytracker.bodyfat.model.BodyFatEntry;
import org.springframework.data.jpa.repository.JpaRepository;

import java.time.LocalDate;
import java.util.List;
import java.util.Optional;

public interface BodyFatEntryRepository extends JpaRepository<BodyFatEntry, Long> {
    List<BodyFatEntry> findAllByUserIdAndEntryDateBetweenOrderByEntryDateAsc(Long userId, LocalDate from, LocalDate to);

    Optional<BodyFatEntry> findByUserIdAndEntryDate(Long userId, LocalDate entryDate);
}
