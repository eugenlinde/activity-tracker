package dev.eugenlinde.activitytracker.applehealth.controller;

import dev.eugenlinde.activitytracker.activity.ActivityRepository;
import dev.eugenlinde.activitytracker.applehealth.dto.AppleHealthSyncResponse;
import dev.eugenlinde.activitytracker.applehealth.dto.SyncCounts;
import dev.eugenlinde.activitytracker.applehealth.service.AppleHealthSyncService;
import dev.eugenlinde.activitytracker.common.exception.InvalidSyncBodyException;
import dev.eugenlinde.activitytracker.common.exception.InvalidSyncTokenException;
import dev.eugenlinde.activitytracker.config.SecurityConfig;
import dev.eugenlinde.activitytracker.media.MediaRepository;
import dev.eugenlinde.activitytracker.share.ShareRepository;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest;
import org.springframework.context.annotation.Import;
import org.springframework.http.MediaType;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;

import static org.mockito.Mockito.verifyNoInteractions;
import static org.mockito.Mockito.when;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.content;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

@WebMvcTest(AppleHealthSyncController.class)
@Import(SecurityConfig.class)
@ActiveProfiles("test")
class AppleHealthSyncControllerTest {
    private static final String HEADER = "Bearer sync-token";
    private static final String BODY = "{\"weights\":[]}";

    @Autowired
    private MockMvc mockMvc;
    @MockitoBean
    private AppleHealthSyncService syncService;
    @MockitoBean
    private ShareRepository shareRepository;
    @MockitoBean
    private MediaRepository mediaRepository;
    @MockitoBean
    private ActivityRepository activityRepository;

    @Test
    void sync_reachesTheServiceWithoutALoginToken_andReturnsTheCounts() throws Exception {
        when(syncService.sync(HEADER, BODY)).thenReturn(
                new AppleHealthSyncResponse(new SyncCounts(2, 1, 0), new SyncCounts(2, 0, 1)));

        mockMvc.perform(post("/api/apple-health/sync")
                        .header("Authorization", HEADER)
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(BODY))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.weights.saved").value(2))
                .andExpect(jsonPath("$.weights.unchanged").value(1))
                .andExpect(jsonPath("$.weights.skipped").value(0))
                .andExpect(jsonPath("$.bodyFat.saved").value(2))
                .andExpect(jsonPath("$.bodyFat.unchanged").value(0))
                .andExpect(jsonPath("$.bodyFat.skipped").value(1));
    }

    @Test
    void sync_withoutHeaderAndBody_stillReachesTheService() throws Exception {
        when(syncService.sync(null, null)).thenThrow(new InvalidSyncTokenException());

        mockMvc.perform(post("/api/apple-health/sync"))
                .andExpect(status().isUnauthorized())
                .andExpect(content().string("Unauthorized"));
    }

    @Test
    void sync_whenTheTokenIsInvalid_returns401Unauthorized() throws Exception {
        when(syncService.sync("Bearer wrong", BODY)).thenThrow(new InvalidSyncTokenException());

        mockMvc.perform(post("/api/apple-health/sync")
                        .header("Authorization", "Bearer wrong")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(BODY))
                .andExpect(status().isUnauthorized())
                .andExpect(content().string("Unauthorized"));
    }

    @Test
    void sync_whenTheBodyIsNotReadable_returns400WithTheMessage() throws Exception {
        when(syncService.sync(HEADER, "nope")).thenThrow(InvalidSyncBodyException.notReadable());

        mockMvc.perform(post("/api/apple-health/sync")
                        .header("Authorization", HEADER)
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("nope"))
                .andExpect(status().isBadRequest())
                .andExpect(content().string("Sync body is not readable"));
    }

    @Test
    void sync_whenTooManyEntries_returns400WithTheMessage() throws Exception {
        when(syncService.sync(HEADER, BODY)).thenThrow(InvalidSyncBodyException.tooManyEntries());

        mockMvc.perform(post("/api/apple-health/sync")
                        .header("Authorization", HEADER)
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(BODY))
                .andExpect(status().isBadRequest())
                .andExpect(content().string("A sync carries at most 1000 entries"));
    }

    @Test
    void anotherApiPath_withoutLogin_stillReturns401() throws Exception {
        mockMvc.perform(get("/api/weights")).andExpect(status().isUnauthorized());
        mockMvc.perform(get("/api/apple-health")).andExpect(status().isUnauthorized());
        mockMvc.perform(post("/api/apple-health/token")).andExpect(status().isUnauthorized());
        mockMvc.perform(get("/api/weights").header("Authorization", HEADER)).andExpect(status().isUnauthorized());

        verifyNoInteractions(syncService);
    }
}
