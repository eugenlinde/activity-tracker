package dev.eugenlinde.activitytracker.share;

import static org.junit.jupiter.api.Assertions.*;

import dev.eugenlinde.activitytracker.TestcontainersConfiguration;
import dev.eugenlinde.activitytracker.share.model.Share;
import dev.eugenlinde.activitytracker.user.model.Role;
import dev.eugenlinde.activitytracker.user.model.User;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.data.jpa.test.autoconfigure.DataJpaTest;
import org.springframework.boot.jpa.test.autoconfigure.TestEntityManager;
import org.springframework.context.annotation.Import;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.test.context.ActiveProfiles;

@DataJpaTest
@Import(TestcontainersConfiguration.class)
@ActiveProfiles("test")
class ShareRepositoryTest {
    @Autowired
    private TestEntityManager entityManager;

    @Autowired
    private ShareRepository shareRepository;

    @Autowired
    private JdbcTemplate jdbcTemplate;

    @Test
    void existsByViewerId_whenActiveShare_isTrue() {
        User owner = persistUser("repo-owner-a@example.com", Role.USER);
        User viewer = persistUser("repo-viewer-a@example.com", Role.VIEWER);
        persistShare(owner, viewer);
        entityManager.flush();

        assertTrue(shareRepository.existsByViewerId(viewer.getId()));
    }

    @Test
    void existsByViewerId_whenOnlyRevokedShares_isFalse() {
        User owner = persistUser("repo-owner-b@example.com", Role.USER);
        User viewer = persistUser("repo-viewer-b@example.com", Role.VIEWER);
        Share share = persistShare(owner, viewer);
        entityManager.flush();
        shareRepository.delete(share);
        entityManager.flush();
        entityManager.clear();

        assertFalse(shareRepository.existsByViewerId(viewer.getId()));
    }

    @Test
    void existsByViewerId_whenNoShares_isFalse() {
        User viewer = persistUser("repo-viewer-c@example.com", Role.VIEWER);
        entityManager.flush();

        assertFalse(shareRepository.existsByViewerId(viewer.getId()));
    }

    @Test
    void deleteAllRowsByViewerId_removesActiveAndRevokedRowsSoTheUserCanBeDeleted() {
        User ownerOne = persistUser("repo-owner-d1@example.com", Role.USER);
        User ownerTwo = persistUser("repo-owner-d2@example.com", Role.USER);
        User viewer = persistUser("repo-viewer-d@example.com", Role.VIEWER);
        Share revoked = persistShare(ownerOne, viewer);
        persistShare(ownerTwo, viewer);
        entityManager.flush();
        shareRepository.delete(revoked);
        entityManager.flush();
        Long viewerId = viewer.getId();

        shareRepository.deleteAllRowsByViewerId(viewerId);

        Integer remaining =
                jdbcTemplate.queryForObject("select count(*) from shares where viewer_id = ?", Integer.class, viewerId);
        assertEquals(0, remaining);
        shareRepository.flush();
        entityManager.remove(entityManager.find(User.class, viewerId));
        entityManager.flush();
        entityManager.clear();
        assertNull(entityManager.find(User.class, viewerId));
    }

    @Test
    void deleteAllRowsByViewerId_leavesOtherViewersShares() {
        User owner = persistUser("repo-owner-e@example.com", Role.USER);
        User viewer = persistUser("repo-viewer-e1@example.com", Role.VIEWER);
        User other = persistUser("repo-viewer-e2@example.com", Role.VIEWER);
        persistShare(owner, viewer);
        persistShare(owner, other);
        entityManager.flush();

        shareRepository.deleteAllRowsByViewerId(viewer.getId());

        assertFalse(shareRepository.existsByViewerId(viewer.getId()));
        assertTrue(shareRepository.existsByViewerId(other.getId()));
    }

    private Share persistShare(User owner, User viewer) {
        Share share = new Share();
        share.setOwner(owner);
        share.setViewer(viewer);
        return entityManager.persist(share);
    }

    private User persistUser(String email, Role role) {
        User user = new User();
        user.setEmail(email);
        user.setFirstName("First");
        user.setLastName("Last");
        user.setPassword("hash");
        user.setEnabled(true);
        user.setRole(role);
        return entityManager.persist(user);
    }
}
