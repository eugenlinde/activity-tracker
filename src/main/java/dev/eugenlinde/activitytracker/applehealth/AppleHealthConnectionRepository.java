package dev.eugenlinde.activitytracker.applehealth;

import dev.eugenlinde.activitytracker.applehealth.model.AppleHealthConnection;
import org.springframework.data.jpa.repository.JpaRepository;

import java.util.Optional;

public interface AppleHealthConnectionRepository extends JpaRepository<AppleHealthConnection, Long> {
    Optional<AppleHealthConnection> findByUserId(Long userId);

    Optional<AppleHealthConnection> findByTokenHash(String tokenHash);
}
