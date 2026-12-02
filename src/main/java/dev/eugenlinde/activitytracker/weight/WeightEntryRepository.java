package dev.eugenlinde.activitytracker.weight;

import dev.eugenlinde.activitytracker.weight.model.WeightEntry;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;

import java.time.LocalDate;
import java.util.List;
import java.util.Optional;

public interface WeightEntryRepository extends JpaRepository<WeightEntry, Long> {
    List<WeightEntry> findAllByUserIdAndEntryDateBetweenOrderByEntryDateAsc(Long userId, LocalDate from, LocalDate to);

    Optional<WeightEntry> findByUserIdAndEntryDate(Long userId, LocalDate entryDate);

    @Modifying(flushAutomatically = true)
    @Query("delete from WeightEntry e where e.user.id = :userId")
    void deleteAllByUserIdInBulk(@Param("userId") Long userId);
}
