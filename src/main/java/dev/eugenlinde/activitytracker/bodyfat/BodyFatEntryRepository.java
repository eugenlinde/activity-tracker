package dev.eugenlinde.activitytracker.bodyfat;

import dev.eugenlinde.activitytracker.bodyfat.model.BodyFatEntry;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;

import java.time.LocalDate;
import java.util.List;
import java.util.Optional;

public interface BodyFatEntryRepository extends JpaRepository<BodyFatEntry, Long> {
    List<BodyFatEntry> findAllByUserIdAndEntryDateBetweenOrderByEntryDateAsc(Long userId, LocalDate from, LocalDate to);

    Optional<BodyFatEntry> findByUserIdAndEntryDate(Long userId, LocalDate entryDate);

    @Modifying(flushAutomatically = true)
    @Query("delete from BodyFatEntry e where e.user.id = :userId")
    void deleteAllByUserIdInBulk(@Param("userId") Long userId);
}
