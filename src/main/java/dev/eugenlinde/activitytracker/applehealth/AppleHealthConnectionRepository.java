package dev.eugenlinde.activitytracker.applehealth;

import dev.eugenlinde.activitytracker.applehealth.model.AppleHealthConnection;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;

import java.util.Optional;

public interface AppleHealthConnectionRepository extends JpaRepository<AppleHealthConnection, Long> {
    Optional<AppleHealthConnection> findByUserId(Long userId);

    Optional<AppleHealthConnection> findByTokenHash(String tokenHash);

    @Modifying(flushAutomatically = true)
    @Query("delete from AppleHealthConnection c where c.user.id = :userId")
    void deleteAllByUserIdInBulk(@Param("userId") Long userId);
}
