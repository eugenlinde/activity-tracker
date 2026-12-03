package dev.eugenlinde.activitytracker;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;

import dev.eugenlinde.activitytracker.config.SecurityConfig;
import dev.eugenlinde.activitytracker.demo.DemoResetScheduler;
import dev.eugenlinde.activitytracker.user.UserRepository;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.context.ApplicationContext;
import org.springframework.context.annotation.Import;
import org.springframework.test.context.ActiveProfiles;

@Import({TestcontainersConfiguration.class, SecurityConfig.class})
@SpringBootTest
@ActiveProfiles("test")
class ActivityTrackerApplicationTests {
    @Autowired
    private ApplicationContext applicationContext;

    @Autowired
    private UserRepository userRepository;

    @Test
    void contextLoads() {}

    @Test
    void demoIsSwitchedOffInTests_noSchedulerAndNoDemoUser() {
        assertEquals(
                0, applicationContext.getBeansOfType(DemoResetScheduler.class).size());
        assertFalse(userRepository.existsByEmail("demo@demo.invalid"));
    }
}
