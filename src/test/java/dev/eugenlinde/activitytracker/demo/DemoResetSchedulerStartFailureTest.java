package dev.eugenlinde.activitytracker.demo;

import dev.eugenlinde.activitytracker.demo.service.DemoDataService;
import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertDoesNotThrow;
import static org.mockito.Mockito.doThrow;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.verify;

class DemoResetSchedulerStartFailureTest {
    @Test
    void resetAtStart_whenResetFails_doesNotStopTheApplication() {
        DemoDataService demoDataService = mock(DemoDataService.class);
        doThrow(new IllegalStateException("reset failed")).when(demoDataService).reset();
        DemoResetScheduler scheduler = new DemoResetScheduler(demoDataService);

        assertDoesNotThrow(scheduler::resetAtStart);
        verify(demoDataService).reset();
    }
}
