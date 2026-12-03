package dev.eugenlinde.activitytracker.user;

import dev.eugenlinde.activitytracker.user.model.User;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

import java.util.Optional;

@Repository
public interface UserRepository extends JpaRepository<User, Long> {
    Optional<User> findByEmail(String email);
    Optional<User> findFirstByEmailIgnoreCaseOrderByIdAsc(String email);
    Boolean existsByEmail(String email);
}
