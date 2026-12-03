package dev.eugenlinde.activitytracker.demo;

import dev.eugenlinde.activitytracker.demo.service.DemoDataService;
import lombok.extern.slf4j.Slf4j;
import org.springframework.boot.autoconfigure.condition.ConditionalOnProperty;
import org.springframework.boot.context.event.ApplicationReadyEvent;
import org.springframework.context.event.EventListener;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Component;

@Slf4j
@Component
@ConditionalOnProperty(name = "demo.enabled", havingValue = "true")
public class DemoResetScheduler {
    private final DemoDataService demoDataService;

    public DemoResetScheduler(DemoDataService demoDataService) {
        this.demoDataService = demoDataService;
    }

    @Scheduled(cron = "${demo.reset-cron}")
    public void run() {
        demoDataService.reset();
    }

    @EventListener(ApplicationReadyEvent.class)
    public void resetAtStart() {
        try {
            demoDataService.reset();
        } catch (RuntimeException e) {
            log.error("Demo reset at application start failed", e);
        }
    }
}
