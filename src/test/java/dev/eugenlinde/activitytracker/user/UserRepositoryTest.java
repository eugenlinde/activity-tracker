package dev.eugenlinde.activitytracker.user;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import dev.eugenlinde.activitytracker.TestcontainersConfiguration;
import dev.eugenlinde.activitytracker.user.model.Role;
import dev.eugenlinde.activitytracker.user.model.User;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.data.jpa.test.autoconfigure.DataJpaTest;
import org.springframework.boot.jpa.test.autoconfigure.TestEntityManager;
import org.springframework.context.annotation.Import;
import org.springframework.test.context.ActiveProfiles;

@DataJpaTest
@Import(TestcontainersConfiguration.class)
@ActiveProfiles("test")
class UserRepositoryTest {
    @Autowired
    private TestEntityManager entityManager;

    @Autowired
    private UserRepository userRepository;

    @Test
    void stepsGoal_whenNeverTouched_readsBackAsTheDefault() {
        User user = persistUser("goal-default@example.com");
        entityManager.flush();
        entityManager.clear();

        assertEquals(8000, entityManager.find(User.class, user.getId()).getStepsGoal());
    }

    @Test
    void stepsGoal_whenChanged_isPersisted() {
        User user = persistUser("goal-changed@example.com");
        user.setStepsGoal(12000);
        entityManager.flush();
        entityManager.clear();

        assertEquals(12000, entityManager.find(User.class, user.getId()).getStepsGoal());
    }

    @Test
    void stepsGoal_changingOneUser_leavesAnotherUnchanged() {
        User changed = persistUser("goal-one@example.com");
        User untouched = persistUser("goal-two@example.com");
        changed.setStepsGoal(15000);
        entityManager.flush();
        entityManager.clear();

        assertEquals(15000, entityManager.find(User.class, changed.getId()).getStepsGoal());
        assertEquals(8000, entityManager.find(User.class, untouched.getId()).getStepsGoal());
    }

    @Test
    void role_whenNeverSet_readsBackAsUser() {
        User user = persistUser("role-default@example.com");
        entityManager.flush();
        entityManager.clear();

        assertEquals(Role.USER, entityManager.find(User.class, user.getId()).getRole());
    }

    @Test
    void role_whenDemo_readsBackAsDemo() {
        User user = new User();
        user.setEmail("role-demo@example.com");
        user.setFirstName("First");
        user.setLastName("Last");
        user.setPassword("hash");
        user.setEnabled(true);
        user.setRole(Role.DEMO);
        entityManager.persist(user);
        entityManager.flush();
        entityManager.clear();

        assertEquals(Role.DEMO, entityManager.find(User.class, user.getId()).getRole());
    }

    @Test
    void findFirstByEmailIgnoreCase_findsRowStoredWithCapitals() {
        User user = persistUser("Mixed.Case@Example.com");
        entityManager.flush();
        entityManager.clear();

        assertEquals(
                user.getId(),
                userRepository
                        .findFirstByEmailIgnoreCaseOrderByIdAsc("mixed.case@example.com")
                        .orElseThrow()
                        .getId());
    }

    @Test
    void findFirstByEmailIgnoreCase_whenUnknown_returnsEmpty() {
        assertTrue(userRepository
                .findFirstByEmailIgnoreCaseOrderByIdAsc("nobody-here@example.com")
                .isEmpty());
    }

    @Test
    void findFirstByEmailIgnoreCase_whenTwoRowsDifferOnlyByCapitals_returnsLowerId() {
        User older = persistUser("Twin@Example.com");
        persistUser("twin@example.com");
        entityManager.flush();
        entityManager.clear();

        assertEquals(
                older.getId(),
                userRepository
                        .findFirstByEmailIgnoreCaseOrderByIdAsc("TWIN@example.com")
                        .orElseThrow()
                        .getId());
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
}
