package dev.eugenlinde.activitytracker.user;

import dev.eugenlinde.activitytracker.user.model.User;
import java.util.Optional;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

@Repository
public interface UserRepository extends JpaRepository<User, Long> {
    Optional<User> findByEmail(String email);

    Optional<User> findFirstByEmailIgnoreCaseOrderByIdAsc(String email);

    Boolean existsByEmail(String email);
}
