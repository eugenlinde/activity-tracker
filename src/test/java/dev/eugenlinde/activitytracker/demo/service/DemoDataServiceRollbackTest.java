package dev.eugenlinde.activitytracker.demo.service;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.doThrow;

import dev.eugenlinde.activitytracker.TestcontainersConfiguration;
import dev.eugenlinde.activitytracker.activity.ActivityRepository;
import dev.eugenlinde.activitytracker.demo.DemoDataGenerator;
import dev.eugenlinde.activitytracker.demo.DemoTestCleanup;
import dev.eugenlinde.activitytracker.media.storage.StorageService;
import dev.eugenlinde.activitytracker.user.UserRepository;
import dev.eugenlinde.activitytracker.user.model.User;
import dev.eugenlinde.activitytracker.weight.WeightEntryRepository;
import java.time.LocalDate;
import javax.sql.DataSource;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.context.annotation.Import;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.context.bean.override.mockito.MockitoSpyBean;

@SpringBootTest
@Import(TestcontainersConfiguration.class)
@ActiveProfiles("test")
class DemoDataServiceRollbackTest {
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
    private DataSource dataSource;

    @MockitoSpyBean
    private DemoDataGenerator demoDataGenerator;

    @MockitoBean
    private StorageService storageService;

    @AfterEach
    void cleanUp() {
        DemoTestCleanup.deleteUsersWithAllTheirRows(dataSource, DemoDataService.DEMO_EMAIL);
    }

    @Test
    void reset_whenGenerationFails_rollsBackAndKeepsTheOldDataAndUser() {
        demoDataService.reset();
        User demo = userRepository.findByEmail(DemoDataService.DEMO_EMAIL).orElseThrow();
        demo.setFirstName("Visitor");
        demo.setStepsGoal(12345);
        User saved = userRepository.save(demo);
        Long id = saved.getId();
        String passwordBefore = saved.getPassword();
        int weightsBefore = weightCount(id);
        int activitiesBefore = activityRepository.findAllByUserId(id).size();
        doThrow(new IllegalStateException("generation failed"))
                .when(demoDataGenerator)
                .generate(any());

        assertThrows(IllegalStateException.class, demoDataService::reset);

        User after = userRepository.findById(id).orElseThrow();
        assertEquals("Visitor", after.getFirstName());
        assertEquals(12345, after.getStepsGoal());
        assertEquals(passwordBefore, after.getPassword());
        assertEquals(90, weightsBefore);
        assertEquals(weightsBefore, weightCount(id));
        assertEquals(activitiesBefore, activityRepository.findAllByUserId(id).size());
    }

    private int weightCount(Long userId) {
        int count = weightEntryRepository
                .findAllByUserIdAndEntryDateBetweenOrderByEntryDateAsc(userId, FROM, TO)
                .size();
        return count;
    }
}
