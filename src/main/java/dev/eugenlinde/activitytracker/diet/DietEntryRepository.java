package dev.eugenlinde.activitytracker.diet;

import dev.eugenlinde.activitytracker.diet.model.DietEntry;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;

import java.time.LocalDate;
import java.util.List;
import java.util.Optional;

public interface DietEntryRepository extends JpaRepository<DietEntry, Long> {
    List<DietEntry> findAllByUserIdAndEntryDateBetweenOrderByEntryDateAsc(Long userId, LocalDate from, LocalDate to);

    Optional<DietEntry> findByUserIdAndEntryDate(Long userId, LocalDate entryDate);

    @Modifying(flushAutomatically = true)
    @Query("delete from DietEntry e where e.user.id = :userId")
    void deleteAllByUserIdInBulk(@Param("userId") Long userId);
}
