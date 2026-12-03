package dev.eugenlinde.activitytracker.demo.service;

import dev.eugenlinde.activitytracker.activity.ActivityRepository;
import dev.eugenlinde.activitytracker.activity.model.Activity;
import dev.eugenlinde.activitytracker.applehealth.AppleHealthConnectionRepository;
import dev.eugenlinde.activitytracker.bodyfat.BodyFatEntryRepository;
import dev.eugenlinde.activitytracker.bodyfat.model.BodyFatEntry;
import dev.eugenlinde.activitytracker.common.EntryDatePolicy;
import dev.eugenlinde.activitytracker.common.EntrySource;
import dev.eugenlinde.activitytracker.demo.DemoData;
import dev.eugenlinde.activitytracker.demo.DemoDataGenerator;
import dev.eugenlinde.activitytracker.diet.DietEntryRepository;
import dev.eugenlinde.activitytracker.diet.model.DietEntry;
import dev.eugenlinde.activitytracker.garmin.GarminConnectionRepository;
import dev.eugenlinde.activitytracker.media.service.MediaService;
import dev.eugenlinde.activitytracker.share.ShareRepository;
import dev.eugenlinde.activitytracker.steps.StepEntryRepository;
import dev.eugenlinde.activitytracker.steps.model.StepEntry;
import dev.eugenlinde.activitytracker.steps.model.StepSource;
import dev.eugenlinde.activitytracker.user.UserRepository;
import dev.eugenlinde.activitytracker.user.model.Role;
import dev.eugenlinde.activitytracker.user.model.User;
import dev.eugenlinde.activitytracker.weight.WeightEntryRepository;
import dev.eugenlinde.activitytracker.weight.model.WeightEntry;
import java.security.SecureRandom;
import java.util.Base64;
import java.util.List;
import lombok.extern.slf4j.Slf4j;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Slf4j
@Service
public class DemoDataService {
    public static final String DEMO_EMAIL = "demo@demo.invalid";
    public static final int DEMO_STEPS_GOAL = 8000;

    private final UserRepository userRepository;
    private final ActivityRepository activityRepository;
    private final WeightEntryRepository weightEntryRepository;
    private final BodyFatEntryRepository bodyFatEntryRepository;
    private final StepEntryRepository stepEntryRepository;
    private final DietEntryRepository dietEntryRepository;
    private final GarminConnectionRepository garminConnectionRepository;
    private final AppleHealthConnectionRepository appleHealthConnectionRepository;
    private final ShareRepository shareRepository;
    private final MediaService mediaService;
    private final DemoDataGenerator demoDataGenerator;
    private final EntryDatePolicy entryDatePolicy;
    private final PasswordEncoder passwordEncoder;
    private final SecureRandom secureRandom = new SecureRandom();

    public DemoDataService(
            UserRepository userRepository,
            ActivityRepository activityRepository,
            WeightEntryRepository weightEntryRepository,
            BodyFatEntryRepository bodyFatEntryRepository,
            StepEntryRepository stepEntryRepository,
            DietEntryRepository dietEntryRepository,
            GarminConnectionRepository garminConnectionRepository,
            AppleHealthConnectionRepository appleHealthConnectionRepository,
            ShareRepository shareRepository,
            MediaService mediaService,
            DemoDataGenerator demoDataGenerator,
            EntryDatePolicy entryDatePolicy,
            PasswordEncoder passwordEncoder) {
        this.userRepository = userRepository;
        this.activityRepository = activityRepository;
        this.weightEntryRepository = weightEntryRepository;
        this.bodyFatEntryRepository = bodyFatEntryRepository;
        this.stepEntryRepository = stepEntryRepository;
        this.dietEntryRepository = dietEntryRepository;
        this.garminConnectionRepository = garminConnectionRepository;
        this.appleHealthConnectionRepository = appleHealthConnectionRepository;
        this.shareRepository = shareRepository;
        this.mediaService = mediaService;
        this.demoDataGenerator = demoDataGenerator;
        this.entryDatePolicy = entryDatePolicy;
        this.passwordEncoder = passwordEncoder;
    }

    @Transactional
    public void reset() {
        User existing = userRepository.findByEmail(DEMO_EMAIL).orElse(null);
        if (existing != null && existing.getRole() != Role.DEMO) {
            log.error(
                    "A user with the demo email exists without the role DEMO; the demo account is not created or reset");
            return;
        }

        User user = existing != null ? existing : new User();
        user.setEmail(DEMO_EMAIL);
        user.setRole(Role.DEMO);
        user.setFirstName("Demo");
        user.setLastName("");
        user.setEnabled(true);
        user.setStepsGoal(DEMO_STEPS_GOAL);
        user.setPassword(passwordEncoder.encode(randomSecret()));
        user = userRepository.save(user);

        deleteDataOf(user.getId());
        insert(user, demoDataGenerator.generate(entryDatePolicy.today()));
    }

    private void deleteDataOf(Long userId) {
        for (Activity activity : activityRepository.findAllByUserId(userId)) {
            mediaService.deleteAllForActivity(activity.getId());
        }
        activityRepository.flush();
        activityRepository.deleteAllByUserIdInBulk(userId);
        weightEntryRepository.deleteAllByUserIdInBulk(userId);
        bodyFatEntryRepository.deleteAllByUserIdInBulk(userId);
        stepEntryRepository.deleteAllByUserIdInBulk(userId);
        dietEntryRepository.deleteAllByUserIdInBulk(userId);
        garminConnectionRepository.deleteAllByUserIdInBulk(userId);
        appleHealthConnectionRepository.deleteAllByUserIdInBulk(userId);
        shareRepository.deleteAllByOwnerIdOrViewerId(userId, userId);
        shareRepository.flush();
    }

    private void insert(User user, DemoData data) {
        weightEntryRepository.saveAll(data.weights().stream()
                .map(point -> {
                    WeightEntry entry = new WeightEntry();
                    entry.setUser(user);
                    entry.setEntryDate(point.date());
                    entry.setWeightKg(point.weightKg());
                    entry.setSource(EntrySource.MANUAL);
                    return entry;
                })
                .toList());

        bodyFatEntryRepository.saveAll(data.bodyFats().stream()
                .map(point -> {
                    BodyFatEntry entry = new BodyFatEntry();
                    entry.setUser(user);
                    entry.setEntryDate(point.date());
                    entry.setBodyFatPercent(point.bodyFatPercent());
                    entry.setSource(EntrySource.MANUAL);
                    return entry;
                })
                .toList());

        stepEntryRepository.saveAll(data.steps().stream()
                .map(point -> {
                    StepEntry entry = new StepEntry();
                    entry.setUser(user);
                    entry.setEntryDate(point.date());
                    entry.setSteps(point.steps());
                    entry.setSource(StepSource.MANUAL);
                    return entry;
                })
                .toList());

        dietEntryRepository.saveAll(data.diets().stream()
                .map(point -> {
                    DietEntry entry = new DietEntry();
                    entry.setUser(user);
                    entry.setEntryDate(point.date());
                    entry.setStatus(point.status());
                    entry.setComment(point.comment());
                    return entry;
                })
                .toList());

        List<Activity> activities = data.activities().stream()
                .map(point -> {
                    Activity activity = new Activity();
                    activity.setUser(user);
                    activity.setActivityType(point.activityType());
                    activity.setStartedAt(point.startedAt());
                    activity.setDuration(point.duration());
                    activity.setDetails(point.details());
                    return activity;
                })
                .toList();
        activityRepository.saveAll(activities);
    }

    private String randomSecret() {
        byte[] bytes = new byte[32];
        secureRandom.nextBytes(bytes);
        return Base64.getEncoder().encodeToString(bytes);
    }
}
