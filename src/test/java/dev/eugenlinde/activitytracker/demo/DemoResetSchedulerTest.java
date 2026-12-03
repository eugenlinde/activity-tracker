package dev.eugenlinde.activitytracker.demo;

import static org.junit.jupiter.api.Assertions.assertEquals;

import dev.eugenlinde.activitytracker.TestcontainersConfiguration;
import dev.eugenlinde.activitytracker.demo.service.DemoDataService;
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

@SpringBootTest(properties = "demo.enabled=true")
@Import(TestcontainersConfiguration.class)
@ActiveProfiles("test")
class DemoResetSchedulerTest {
    @Autowired
    private UserRepository userRepository;

    @Autowired
    private WeightEntryRepository weightEntryRepository;

    @Autowired
    private DataSource dataSource;

    @AfterEach
    void cleanUp() {
        DemoTestCleanup.deleteUsersWithAllTheirRows(dataSource, DemoDataService.DEMO_EMAIL);
    }

    @Test
    void applicationStart_createsTheDemoUserWithNinetyDaysOfWeight() {
        User demo = userRepository.findByEmail(DemoDataService.DEMO_EMAIL).orElseThrow();

        assertEquals(
                90,
                weightEntryRepository
                        .findAllByUserIdAndEntryDateBetweenOrderByEntryDateAsc(
                                demo.getId(), LocalDate.of(2000, 1, 1), LocalDate.of(2100, 1, 1))
                        .size());
    }
}
