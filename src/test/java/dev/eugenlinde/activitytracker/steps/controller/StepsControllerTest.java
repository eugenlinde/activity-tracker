package dev.eugenlinde.activitytracker.steps.controller;

import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyInt;
import static org.mockito.Mockito.doThrow;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.verifyNoInteractions;
import static org.mockito.Mockito.when;
import static org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.jwt;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.delete;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.put;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import dev.eugenlinde.activitytracker.activity.ActivityRepository;
import dev.eugenlinde.activitytracker.common.exception.InvalidDateRangeException;
import dev.eugenlinde.activitytracker.common.exception.InvalidEntryDateException;
import dev.eugenlinde.activitytracker.common.exception.StepEntryNotFoundException;
import dev.eugenlinde.activitytracker.common.exception.UserNotFoundException;
import dev.eugenlinde.activitytracker.config.SecurityConfig;
import dev.eugenlinde.activitytracker.media.MediaRepository;
import dev.eugenlinde.activitytracker.share.ShareRepository;
import dev.eugenlinde.activitytracker.steps.dto.StepsGoalResponse;
import dev.eugenlinde.activitytracker.steps.dto.StepsResponse;
import dev.eugenlinde.activitytracker.steps.dto.StepsSummaryResponse;
import dev.eugenlinde.activitytracker.steps.service.StepsService;
import java.time.LocalDate;
import java.util.List;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.ValueSource;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest;
import org.springframework.context.annotation.Import;
import org.springframework.http.MediaType;
import org.springframework.security.core.authority.SimpleGrantedAuthority;
import org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.JwtRequestPostProcessor;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;

@WebMvcTest(StepsController.class)
@Import(SecurityConfig.class)
@ActiveProfiles("test")
class StepsControllerTest {
    private static final LocalDate DATE = LocalDate.parse("2026-11-13");

    @Autowired
    private MockMvc mockMvc;

    @MockitoBean
    private StepsService stepsService;

    @MockitoBean
    private ShareRepository shareRepository;

    @MockitoBean
    private MediaRepository mediaRepository;

    @MockitoBean
    private ActivityRepository activityRepository;

    private final Long userId = 7L;

    private static JwtRequestPostProcessor authenticatedAs(Long userId) {
        return jwt().jwt(builder -> builder.subject(String.valueOf(userId)))
                .authorities(new SimpleGrantedAuthority("ROLE_USER"));
    }

    @Test
    void getSteps_withoutToken_returns401() throws Exception {
        mockMvc.perform(get("/api/steps")).andExpect(status().isUnauthorized());

        verifyNoInteractions(stepsService);
    }

    @Test
    void putSteps_withoutToken_returns401() throws Exception {
        mockMvc.perform(put("/api/steps/2026-11-13")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"steps\": 9870}"))
                .andExpect(status().isUnauthorized());

        verifyNoInteractions(stepsService);
    }

    @Test
    void deleteSteps_withoutToken_returns401() throws Exception {
        mockMvc.perform(delete("/api/steps/2026-11-13")).andExpect(status().isUnauthorized());

        verifyNoInteractions(stepsService);
    }

    @Test
    void getSteps_withoutRange_asksTheServiceForTheCallersDefaultRange() throws Exception {
        when(stepsService.findAll(userId, null, null)).thenReturn(List.of(new StepsResponse(DATE, 9870)));

        mockMvc.perform(get("/api/steps").with(authenticatedAs(userId)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.length()").value(1))
                .andExpect(jsonPath("$[0].date").value("2026-11-13"))
                .andExpect(jsonPath("$[0].steps").value(9870));
    }

    @Test
    void getSteps_withRange_passesTheRangeAndTheCallersId() throws Exception {
        when(stepsService.findAll(userId, LocalDate.parse("2026-10-01"), LocalDate.parse("2026-11-13")))
                .thenReturn(List.of());

        mockMvc.perform(get("/api/steps?from=2026-10-01&to=2026-11-13").with(authenticatedAs(userId)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.length()").value(0));

        verify(stepsService).findAll(userId, LocalDate.parse("2026-10-01"), LocalDate.parse("2026-11-13"));
    }

    @Test
    void getSteps_withMalformedDate_returns400() throws Exception {
        mockMvc.perform(get("/api/steps?to=tomorrow").with(authenticatedAs(userId)))
                .andExpect(status().isBadRequest());

        verifyNoInteractions(stepsService);
    }

    @Test
    void putSteps_withValidBody_returnsTheSavedEntry() throws Exception {
        when(stepsService.upsert(userId, DATE, 9870)).thenReturn(new StepsResponse(DATE, 9870));

        mockMvc.perform(put("/api/steps/2026-11-13")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"steps\": 9870}"))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.date").value("2026-11-13"))
                .andExpect(jsonPath("$.steps").value(9870));
    }

    @ParameterizedTest
    @ValueSource(
            strings = {
                "{}",
                "{\"steps\": null}",
                "{\"steps\": -1}",
                "{\"steps\": 100001}",
                "{\"steps\": 9870.5}",
                "{\"steps\": \"many\"}"
            })
    void putSteps_withInvalidBody_returns400AndSavesNothing(String body) throws Exception {
        mockMvc.perform(put("/api/steps/2026-11-13")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(body))
                .andExpect(status().isBadRequest());

        verifyNoInteractions(stepsService);
    }

    @ParameterizedTest
    @ValueSource(ints = {0, 100000})
    void putSteps_atTheEdgesOfTheAllowedRange_isAccepted(int steps) throws Exception {
        when(stepsService.upsert(userId, DATE, steps)).thenReturn(new StepsResponse(DATE, steps));

        mockMvc.perform(put("/api/steps/2026-11-13")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"steps\": " + steps + "}"))
                .andExpect(status().isOk());
    }

    @Test
    void putSteps_withMalformedDateInPath_returns400() throws Exception {
        mockMvc.perform(put("/api/steps/13-11-2026")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"steps\": 9870}"))
                .andExpect(status().isBadRequest());

        verifyNoInteractions(stepsService);
    }

    @Test
    void putSteps_whenServiceRejectsTheDate_returns400() throws Exception {
        when(stepsService.upsert(userId, DATE, 9870)).thenThrow(new InvalidEntryDateException());

        mockMvc.perform(put("/api/steps/2026-11-13")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"steps\": 9870}"))
                .andExpect(status().isBadRequest());
    }

    @Test
    void deleteSteps_whenEntryExists_returns204() throws Exception {
        mockMvc.perform(delete("/api/steps/2026-11-13").with(authenticatedAs(userId)))
                .andExpect(status().isNoContent());

        verify(stepsService).delete(userId, DATE);
    }

    @Test
    void getSummary_withoutToken_returns401() throws Exception {
        mockMvc.perform(get("/api/steps/summary?from=2026-10-01&to=2026-11-13")).andExpect(status().isUnauthorized());

        verifyNoInteractions(stepsService);
    }

    @Test
    void getSummary_withRange_returnsTheSummaryForTheCaller() throws Exception {
        LocalDate from = LocalDate.parse("2026-10-01");
        when(stepsService.summarize(userId, from, DATE))
                .thenReturn(new StepsSummaryResponse(from, DATE, 2, 17870, 8935, new StepsResponse(DATE, 9870)));

        mockMvc.perform(get("/api/steps/summary?from=2026-10-01&to=2026-11-13").with(authenticatedAs(userId)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.from").value("2026-10-01"))
                .andExpect(jsonPath("$.to").value("2026-11-13"))
                .andExpect(jsonPath("$.daysLogged").value(2))
                .andExpect(jsonPath("$.totalSteps").value(17870))
                .andExpect(jsonPath("$.averagePerLoggedDay").value(8935))
                .andExpect(jsonPath("$.bestDay.date").value("2026-11-13"))
                .andExpect(jsonPath("$.bestDay.steps").value(9870));
    }

    @Test
    void getSummary_withoutFrom_returns400() throws Exception {
        mockMvc.perform(get("/api/steps/summary?to=2026-11-13").with(authenticatedAs(userId)))
                .andExpect(status().isBadRequest());

        verifyNoInteractions(stepsService);
    }

    @Test
    void getSummary_withoutTo_returns400() throws Exception {
        mockMvc.perform(get("/api/steps/summary?from=2026-10-01").with(authenticatedAs(userId)))
                .andExpect(status().isBadRequest());

        verifyNoInteractions(stepsService);
    }

    @Test
    void getSummary_withMalformedDate_returns400() throws Exception {
        mockMvc.perform(get("/api/steps/summary?from=01-10-2026&to=2026-11-13").with(authenticatedAs(userId)))
                .andExpect(status().isBadRequest());

        verifyNoInteractions(stepsService);
    }

    @Test
    void getSummary_whenServiceRejectsTheRange_returns400() throws Exception {
        LocalDate from = LocalDate.parse("2026-11-13");
        when(stepsService.summarize(userId, from, DATE))
                .thenThrow(new InvalidDateRangeException("'from' must not be after 'to'"));

        mockMvc.perform(get("/api/steps/summary?from=2026-11-13&to=2026-11-13").with(authenticatedAs(userId)))
                .andExpect(status().isBadRequest());
    }

    @Test
    void deleteSteps_whenNoEntry_returns404() throws Exception {
        doThrow(new StepEntryNotFoundException()).when(stepsService).delete(userId, DATE);

        mockMvc.perform(delete("/api/steps/2026-11-13").with(authenticatedAs(userId)))
                .andExpect(status().isNotFound());
    }

    @Test
    void getGoal_withoutToken_returns401() throws Exception {
        mockMvc.perform(get("/api/steps/goal")).andExpect(status().isUnauthorized());

        verifyNoInteractions(stepsService);
    }

    @Test
    void putGoal_withoutToken_returns401() throws Exception {
        mockMvc.perform(put("/api/steps/goal")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"goal\": 10000}"))
                .andExpect(status().isUnauthorized());

        verifyNoInteractions(stepsService);
    }

    @Test
    void getGoal_returnsTheCallersGoal() throws Exception {
        when(stepsService.findGoal(userId)).thenReturn(new StepsGoalResponse(9500));

        mockMvc.perform(get("/api/steps/goal").with(authenticatedAs(userId)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.goal").value(9500));

        verify(stepsService).findGoal(userId);
    }

    @Test
    void putGoal_withValidBody_returnsTheSavedGoal() throws Exception {
        when(stepsService.updateGoal(userId, 10000)).thenReturn(new StepsGoalResponse(10000));

        mockMvc.perform(put("/api/steps/goal")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"goal\": 10000}"))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.goal").value(10000));

        verify(stepsService).updateGoal(userId, 10000);
        verify(stepsService, never()).upsert(any(), any(), anyInt());
    }

    @ParameterizedTest
    @ValueSource(
            strings = {
                "{}",
                "{\"goal\": null}",
                "{\"goal\": 0}",
                "{\"goal\": -1}",
                "{\"goal\": 100001}",
                "{\"goal\": 9000.5}",
                "{\"goal\": \"many\"}"
            })
    void putGoal_withInvalidBody_returns400AndSavesNothing(String body) throws Exception {
        mockMvc.perform(put("/api/steps/goal")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(body))
                .andExpect(status().isBadRequest());

        verifyNoInteractions(stepsService);
    }

    @ParameterizedTest
    @ValueSource(ints = {1, 100000})
    void putGoal_atTheEdgesOfTheAllowedRange_isAccepted(int goal) throws Exception {
        when(stepsService.updateGoal(userId, goal)).thenReturn(new StepsGoalResponse(goal));

        mockMvc.perform(put("/api/steps/goal")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"goal\": " + goal + "}"))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.goal").value(goal));
    }

    @Test
    void getGoal_whenUserIsGone_returns404() throws Exception {
        when(stepsService.findGoal(userId)).thenThrow(new UserNotFoundException());

        mockMvc.perform(get("/api/steps/goal").with(authenticatedAs(userId))).andExpect(status().isNotFound());
    }

    @Test
    void putGoal_whenUserIsGone_returns404() throws Exception {
        when(stepsService.updateGoal(userId, 10000)).thenThrow(new UserNotFoundException());

        mockMvc.perform(put("/api/steps/goal")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"goal\": 10000}"))
                .andExpect(status().isNotFound());
    }
}
