package dev.eugenlinde.activitytracker.demo.service;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.verify;

import dev.eugenlinde.activitytracker.TestcontainersConfiguration;
import dev.eugenlinde.activitytracker.activity.ActivityRepository;
import dev.eugenlinde.activitytracker.activity.model.Activity;
import dev.eugenlinde.activitytracker.activity.model.ActivityType;
import dev.eugenlinde.activitytracker.activity.model.Exercise;
import dev.eugenlinde.activitytracker.activity.model.Session;
import dev.eugenlinde.activitytracker.activity.model.WorkoutSet;
import dev.eugenlinde.activitytracker.applehealth.AppleHealthConnectionRepository;
import dev.eugenlinde.activitytracker.applehealth.model.AppleHealthConnection;
import dev.eugenlinde.activitytracker.bodyfat.BodyFatEntryRepository;
import dev.eugenlinde.activitytracker.bodyfat.model.BodyFatEntry;
import dev.eugenlinde.activitytracker.common.EntryDatePolicy;
import dev.eugenlinde.activitytracker.demo.DemoTestCleanup;
import dev.eugenlinde.activitytracker.diet.DietEntryRepository;
import dev.eugenlinde.activitytracker.diet.model.DietEntry;
import dev.eugenlinde.activitytracker.diet.model.DietStatus;
import dev.eugenlinde.activitytracker.garmin.GarminConnectionRepository;
import dev.eugenlinde.activitytracker.garmin.model.GarminConnection;
import dev.eugenlinde.activitytracker.media.MediaRepository;
import dev.eugenlinde.activitytracker.media.model.Media;
import dev.eugenlinde.activitytracker.media.storage.StorageService;
import dev.eugenlinde.activitytracker.share.ShareRepository;
import dev.eugenlinde.activitytracker.share.model.Share;
import dev.eugenlinde.activitytracker.steps.StepEntryRepository;
import dev.eugenlinde.activitytracker.steps.model.StepEntry;
import dev.eugenlinde.activitytracker.user.UserRepository;
import dev.eugenlinde.activitytracker.user.model.Role;
import dev.eugenlinde.activitytracker.user.model.User;
import dev.eugenlinde.activitytracker.weight.WeightEntryRepository;
import dev.eugenlinde.activitytracker.weight.model.WeightEntry;
import java.math.BigDecimal;
import java.time.Duration;
import java.time.Instant;
import java.time.LocalDate;
import java.util.ArrayList;
import java.util.List;
import javax.sql.DataSource;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.context.annotation.Import;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.context.bean.override.mockito.MockitoBean;

@SpringBootTest
@Import(TestcontainersConfiguration.class)
@ActiveProfiles("test")
class DemoDataServiceTest {
    private static final String OTHER_EMAIL = "demo-test-other@example.com";
    private static final String THIRD_EMAIL = "demo-test-third@example.com";
    private static final LocalDate FROM = LocalDate.of(2000, 1, 1);
    private static final LocalDate TO = LocalDate.of(2100, 1, 1);

    @Autowired
    private DemoDataService demoDataService;

    @Autowired
    private UserRepository userRepository;

    @Autowired
    private ActivityRepository activityRepository;

    @Autowired
    private WeightEntryRepository weightEntryRepository;

    @Autowired
    private BodyFatEntryRepository bodyFatEntryRepository;

    @Autowired
    private StepEntryRepository stepEntryRepository;

    @Autowired
    private DietEntryRepository dietEntryRepository;

    @Autowired
    private GarminConnectionRepository garminConnectionRepository;

    @Autowired
    private AppleHealthConnectionRepository appleHealthConnectionRepository;

    @Autowired
    private MediaRepository mediaRepository;

    @Autowired
    private ShareRepository shareRepository;

    @Autowired
    private PasswordEncoder passwordEncoder;

    @Autowired
    private EntryDatePolicy entryDatePolicy;

    @Autowired
    private DataSource dataSource;

    @MockitoBean
    private StorageService storageService;

    @AfterEach
    void cleanUp() {
        DemoTestCleanup.deleteUsersWithAllTheirRows(dataSource, DemoDataService.DEMO_EMAIL, OTHER_EMAIL, THIRD_EMAIL);
    }

    @Test
    void reset_firstTime_createsTheDemoUserAndItsData() {
        demoDataService.reset();

        User demo = demoUser();
        assertEquals(Role.DEMO, demo.getRole());
        assertEquals("demo@demo.invalid", demo.getEmail());
        assertEquals("Demo", demo.getFirstName());
        assertEquals("", demo.getLastName());
        assertTrue(demo.isEnabled());
        assertEquals(8000, demo.getStepsGoal());
        List<WeightEntry> weights = weights(demo.getId());
        List<StepEntry> steps = steps(demo.getId());
        assertEquals(90, weights.size());
        assertEquals(90, steps.size());
        assertEquals(entryDatePolicy.today(), weights.getLast().getEntryDate());
        assertEquals(entryDatePolicy.today(), steps.getLast().getEntryDate());
        assertFalse(activityRepository.findAllByUserId(demo.getId()).isEmpty());
        assertFalse(bodyFatEntryRepository
                .findAllByUserIdAndEntryDateBetweenOrderByEntryDateAsc(demo.getId(), FROM, TO)
                .isEmpty());
        assertFalse(dietEntryRepository
                .findAllByUserIdAndEntryDateBetweenOrderByEntryDateAsc(demo.getId(), FROM, TO)
                .isEmpty());
    }

    @Test
    void reset_secondTimeOnTheSameDay_keepsTheUserAndGivesTheSameData() {
        demoDataService.reset();
        User before = demoUser();
        List<Object> contentBefore = content(before.getId());

        demoDataService.reset();

        User after = demoUser();
        assertEquals(before.getId(), after.getId());
        assertEquals(
                1,
                userRepository.findAll().stream()
                        .filter(u -> u.getEmail().equals(DemoDataService.DEMO_EMAIL))
                        .count());
        assertEquals(90, weights(after.getId()).size());
        assertEquals(90, steps(after.getId()).size());
        assertEquals(contentBefore, content(after.getId()));
    }

    @Test
    void reset_restoresEverythingAVisitorCouldChange() {
        demoDataService.reset();
        User demo = demoUser();
        demo.setFirstName("Hacked");
        demo.setLastName("Visitor");
        demo.setStepsGoal(12345);
        demo.setEnabled(false);
        demo.setPassword(passwordEncoder.encode("known-password"));
        userRepository.save(demo);

        demoDataService.reset();

        User restored = demoUser();
        assertEquals("Demo", restored.getFirstName());
        assertEquals("", restored.getLastName());
        assertEquals(8000, restored.getStepsGoal());
        assertTrue(restored.isEnabled());
        assertFalse(passwordEncoder.matches("known-password", restored.getPassword()));
    }

    @Test
    void reset_replacesThePasswordHashEveryTime() {
        demoDataService.reset();
        String first = demoUser().getPassword();
        demoDataService.reset();
        String second = demoUser().getPassword();

        assertFalse(first.isBlank());
        assertFalse(second.isBlank());
        assertNotEquals(first, second);
    }

    @Test
    void reset_leavesAnotherUsersRowsUnchanged() {
        demoDataService.reset();
        User other = saveUser(OTHER_EMAIL, Role.USER);
        other.setStepsGoal(12000);
        other = userRepository.save(other);
        User third = saveUser(THIRD_EMAIL, Role.USER);
        fillEveryTable(other, third, "other-storage-key");
        List<Object> otherBefore = snapshot(other.getId());
        List<Object> thirdBefore = snapshot(third.getId());

        demoDataService.reset();

        assertEquals(otherBefore, snapshot(other.getId()));
        assertEquals(thirdBefore, snapshot(third.getId()));
        verify(storageService, never()).delete("other-storage-key");
    }

    @Test
    void reset_removesWhatBelongsToTheDemoUser() {
        demoDataService.reset();
        User demo = demoUser();
        User other = saveUser(OTHER_EMAIL, Role.USER);
        Activity extra = newActivity(demo);
        extra = activityRepository.save(extra);
        Media media = new Media();
        media.setActivity(extra);
        media.setStorageKey("demo-leftover-key");
        media.setContentType("image/jpeg");
        mediaRepository.save(media);
        GarminConnection garmin = new GarminConnection();
        garmin.setUser(demo);
        garmin.setApiKey("garmin-key");
        garminConnectionRepository.save(garmin);
        AppleHealthConnection apple = new AppleHealthConnection();
        apple.setUser(demo);
        apple.setTokenHash("demo-token-hash");
        apple.setTokenCreatedAt(Instant.now());
        appleHealthConnectionRepository.save(apple);
        shareRepository.save(share(demo, other));
        shareRepository.save(share(other, demo));
        Long extraId = extra.getId();

        demoDataService.reset();

        verify(storageService).delete("demo-leftover-key");
        assertTrue(mediaRepository.findAllByActivityId(extraId).isEmpty());
        assertTrue(activityRepository.findById(extraId).isEmpty());
        assertTrue(garminConnectionRepository.findByUserId(demo.getId()).isEmpty());
        assertTrue(appleHealthConnectionRepository.findByUserId(demo.getId()).isEmpty());
        assertFalse(shareRepository.existsByOwnerIdAndViewerId(demo.getId(), other.getId()));
        assertFalse(shareRepository.existsByOwnerIdAndViewerId(other.getId(), demo.getId()));
    }

    @Test
    void reset_whenTheDemoEmailBelongsToARegularUser_changesNothing() {
        User regular = saveUser(DemoDataService.DEMO_EMAIL, Role.USER);
        regular.setFirstName("Real");
        regular.setStepsGoal(5000);
        regular = userRepository.save(regular);
        WeightEntry weight = newWeight(regular, LocalDate.of(2026, 1, 1));
        weightEntryRepository.save(weight);
        List<Object> before = snapshot(regular.getId());

        demoDataService.reset();

        assertEquals(before, snapshot(regular.getId()));
        assertEquals(Role.USER, demoUser().getRole());
        assertEquals(1, weights(regular.getId()).size());
        assertTrue(steps(regular.getId()).isEmpty());
        assertTrue(activityRepository.findAllByUserId(regular.getId()).isEmpty());
        assertTrue(dietEntryRepository
                .findAllByUserIdAndEntryDateBetweenOrderByEntryDateAsc(regular.getId(), FROM, TO)
                .isEmpty());
    }

    private User demoUser() {
        return userRepository.findByEmail(DemoDataService.DEMO_EMAIL).orElseThrow();
    }

    private User saveUser(String email, Role role) {
        User user = new User();
        user.setEmail(email);
        user.setFirstName("First");
        user.setLastName("Last");
        user.setPassword(passwordEncoder.encode("some-password"));
        user.setEnabled(true);
        user.setRole(role);
        return userRepository.save(user);
    }

    private List<WeightEntry> weights(Long userId) {
        return weightEntryRepository.findAllByUserIdAndEntryDateBetweenOrderByEntryDateAsc(userId, FROM, TO);
    }

    private List<StepEntry> steps(Long userId) {
        return stepEntryRepository.findAllByUserIdAndEntryDateBetweenOrderByEntryDateAsc(userId, FROM, TO);
    }

    private List<Object> content(Long userId) {
        List<Object> content = new ArrayList<>();
        weights(userId).forEach(e -> content.add(List.of("weight", e.getEntryDate(), e.getWeightKg(), e.getSource())));
        steps(userId).forEach(e -> content.add(List.of("steps", e.getEntryDate(), e.getSteps(), e.getSource())));
        bodyFatEntryRepository
                .findAllByUserIdAndEntryDateBetweenOrderByEntryDateAsc(userId, FROM, TO)
                .forEach(e -> content.add(List.of("bodyFat", e.getEntryDate(), e.getBodyFatPercent())));
        dietEntryRepository
                .findAllByUserIdAndEntryDateBetweenOrderByEntryDateAsc(userId, FROM, TO)
                .forEach(e ->
                        content.add(List.of("diet", e.getEntryDate(), e.getStatus(), String.valueOf(e.getComment()))));
        activityRepository.findAllByUserId(userId).stream()
                .sorted((a, b) -> a.getStartedAt().compareTo(b.getStartedAt()))
                .forEach(a -> content.add(List.of(
                        "activity",
                        a.getActivityType(),
                        a.getStartedAt(),
                        a.getDuration(),
                        a.getDetails() == null ? "none" : a.getDetails())));
        return content;
    }

    private List<Object> snapshot(Long userId) {
        JdbcTemplate jdbc = new JdbcTemplate(dataSource);
        List<Object> rows = new ArrayList<>();
        rows.add(jdbc.queryForList("select * from users where id = ?", userId));
        for (String table : List.of(
                "activities",
                "weight_entries",
                "body_fat_entries",
                "step_entries",
                "diet_entries",
                "garmin_connections",
                "apple_health_connections")) {
            rows.add(jdbc.queryForList("select * from " + table + " where user_id = ? order by id", userId));
        }
        rows.add(jdbc.queryForList(
                "select * from media where activity_id in (select id from activities where user_id = ?) order by id",
                userId));
        rows.add(jdbc.queryForList(
                "select * from shares where owner_id = ? or viewer_id = ? order by id", userId, userId));
        return rows;
    }

    private void fillEveryTable(User owner, User viewer, String storageKey) {
        Activity activity = activityRepository.save(newActivity(owner));
        Media media = new Media();
        media.setActivity(activity);
        media.setStorageKey(storageKey);
        media.setContentType("image/jpeg");
        mediaRepository.save(media);
        weightEntryRepository.save(newWeight(owner, LocalDate.of(2026, 11, 1)));
        BodyFatEntry bodyFat = new BodyFatEntry();
        bodyFat.setUser(owner);
        bodyFat.setEntryDate(LocalDate.of(2026, 11, 1));
        bodyFat.setBodyFatPercent(new BigDecimal("20.5"));
        bodyFatEntryRepository.save(bodyFat);
        StepEntry step = new StepEntry();
        step.setUser(owner);
        step.setEntryDate(LocalDate.of(2026, 11, 1));
        step.setSteps(7000);
        stepEntryRepository.save(step);
        DietEntry diet = new DietEntry();
        diet.setUser(owner);
        diet.setEntryDate(LocalDate.of(2026, 11, 1));
        diet.setStatus(DietStatus.ON_PLAN);
        diet.setComment("Own comment");
        dietEntryRepository.save(diet);
        GarminConnection garmin = new GarminConnection();
        garmin.setUser(owner);
        garmin.setApiKey("other-garmin-key");
        garminConnectionRepository.save(garmin);
        AppleHealthConnection apple = new AppleHealthConnection();
        apple.setUser(owner);
        apple.setTokenHash("other-token-hash");
        apple.setTokenCreatedAt(Instant.parse("2026-11-01T10:00:00Z"));
        appleHealthConnectionRepository.save(apple);
        shareRepository.save(share(owner, viewer));
    }

    private Activity newActivity(User user) {
        Activity activity = new Activity();
        activity.setUser(user);
        activity.setActivityType(ActivityType.WEIGHTS);
        activity.setStartedAt(Instant.parse("2026-11-01T17:00:00Z"));
        activity.setDuration(Duration.ofMinutes(60));
        activity.setDetails(new Session(
                "1", List.of(new Exercise("Squat", "8-10", "1-2", 3, null, null, List.of(new WorkoutSet(100.0, 8))))));
        return activity;
    }

    private WeightEntry newWeight(User user, LocalDate date) {
        WeightEntry weight = new WeightEntry();
        weight.setUser(user);
        weight.setEntryDate(date);
        weight.setWeightKg(new BigDecimal("75.5"));
        return weight;
    }

    private Share share(User owner, User viewer) {
        Share share = new Share();
        share.setOwner(owner);
        share.setViewer(viewer);
        return share;
    }
}
