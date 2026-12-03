package dev.eugenlinde.activitytracker.applehealth.controller;

import static org.hamcrest.Matchers.containsString;
import static org.hamcrest.Matchers.not;
import static org.mockito.Mockito.doThrow;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.verifyNoInteractions;
import static org.mockito.Mockito.when;
import static org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.jwt;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.delete;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.content;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import dev.eugenlinde.activitytracker.activity.ActivityRepository;
import dev.eugenlinde.activitytracker.applehealth.dto.AppleHealthLastSync;
import dev.eugenlinde.activitytracker.applehealth.dto.AppleHealthStatusResponse;
import dev.eugenlinde.activitytracker.applehealth.dto.AppleHealthTokenResponse;
import dev.eugenlinde.activitytracker.applehealth.dto.SyncCounts;
import dev.eugenlinde.activitytracker.applehealth.service.AppleHealthTokenService;
import dev.eugenlinde.activitytracker.common.exception.SyncTokenNotFoundException;
import dev.eugenlinde.activitytracker.config.SecurityConfig;
import dev.eugenlinde.activitytracker.media.MediaRepository;
import dev.eugenlinde.activitytracker.share.ShareRepository;
import java.time.Instant;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest;
import org.springframework.context.annotation.Import;
import org.springframework.security.core.authority.SimpleGrantedAuthority;
import org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.JwtRequestPostProcessor;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.test.web.servlet.MvcResult;

@WebMvcTest(AppleHealthController.class)
@Import(SecurityConfig.class)
@ActiveProfiles("test")
class AppleHealthControllerTest {
    private static final Long USER_ID = 1L;
    private static final Instant CREATED = Instant.parse("2026-11-30T09:30:00Z");
    private static final Instant SYNCED = Instant.parse("2026-11-30T10:00:00Z");

    @Autowired
    private MockMvc mockMvc;

    @MockitoBean
    private AppleHealthTokenService tokenService;

    @MockitoBean
    private ShareRepository shareRepository;

    @MockitoBean
    private MediaRepository mediaRepository;

    @MockitoBean
    private ActivityRepository activityRepository;

    private static JwtRequestPostProcessor authenticatedAs(Long userId) {
        return jwt().jwt(builder -> builder.subject(String.valueOf(userId)))
                .authorities(new SimpleGrantedAuthority("ROLE_USER"));
    }

    @Test
    void get_withoutAToken_returnsTokenExistsFalse() throws Exception {
        when(tokenService.status(USER_ID)).thenReturn(AppleHealthStatusResponse.noToken());

        mockMvc.perform(get("/api/apple-health").with(authenticatedAs(USER_ID)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.tokenExists").value(false))
                .andExpect(jsonPath("$.tokenCreatedAt").doesNotExist())
                .andExpect(jsonPath("$.lastSync").doesNotExist());
    }

    @Test
    void get_withATokenButNoSyncYet_returnsNoLastSync() throws Exception {
        when(tokenService.status(USER_ID)).thenReturn(new AppleHealthStatusResponse(true, CREATED, null));

        mockMvc.perform(get("/api/apple-health").with(authenticatedAs(USER_ID)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.tokenExists").value(true))
                .andExpect(jsonPath("$.tokenCreatedAt").value("2026-11-30T09:30:00Z"))
                .andExpect(jsonPath("$.lastSync").doesNotExist());
    }

    @Test
    void get_afterASync_returnsTimeAndCounts() throws Exception {
        AppleHealthLastSync lastSync =
                new AppleHealthLastSync(SYNCED, new SyncCounts(1, 2, 3), new SyncCounts(4, 5, 6));
        when(tokenService.status(USER_ID)).thenReturn(new AppleHealthStatusResponse(true, CREATED, lastSync));

        mockMvc.perform(get("/api/apple-health").with(authenticatedAs(USER_ID)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.lastSync.at").value("2026-11-30T10:00:00Z"))
                .andExpect(jsonPath("$.lastSync.weights.saved").value(1))
                .andExpect(jsonPath("$.lastSync.weights.unchanged").value(2))
                .andExpect(jsonPath("$.lastSync.weights.skipped").value(3))
                .andExpect(jsonPath("$.lastSync.bodyFat.saved").value(4))
                .andExpect(jsonPath("$.lastSync.bodyFat.unchanged").value(5))
                .andExpect(jsonPath("$.lastSync.bodyFat.skipped").value(6));
    }

    @Test
    void get_neverContainsATokenOrItsHash() throws Exception {
        when(tokenService.status(USER_ID)).thenReturn(new AppleHealthStatusResponse(true, CREATED, null));

        mockMvc.perform(get("/api/apple-health").with(authenticatedAs(USER_ID)))
                .andExpect(content().string(not(containsString("tokenHash"))))
                .andExpect(content().string(not(containsString("\"token\""))));
    }

    @Test
    void post_createsTheTokenAndReturnsItOnce() throws Exception {
        AppleHealthTokenResponse created =
                new AppleHealthTokenResponse("plain-token", new AppleHealthStatusResponse(true, CREATED, null));
        when(tokenService.createOrReplace(USER_ID)).thenReturn(created);

        MvcResult result = mockMvc.perform(post("/api/apple-health/token").with(authenticatedAs(USER_ID)))
                .andExpect(status().isCreated())
                .andExpect(jsonPath("$.token").value("plain-token"))
                .andExpect(jsonPath("$.status.tokenExists").value(true))
                .andExpect(jsonPath("$.status.tokenCreatedAt").value("2026-11-30T09:30:00Z"))
                .andReturn();

        org.junit.jupiter.api.Assertions.assertFalse(
                result.getResponse().getContentAsString().contains("tokenHash"));
    }

    @Test
    void delete_removesTheToken() throws Exception {
        mockMvc.perform(delete("/api/apple-health/token").with(authenticatedAs(USER_ID)))
                .andExpect(status().isNoContent());

        verify(tokenService).remove(USER_ID);
    }

    @Test
    void delete_withoutAToken_returns404WithTheMessage() throws Exception {
        doThrow(new SyncTokenNotFoundException()).when(tokenService).remove(USER_ID);

        mockMvc.perform(delete("/api/apple-health/token").with(authenticatedAs(USER_ID)))
                .andExpect(status().isNotFound())
                .andExpect(content().string("Sync token not found"));
    }

    @Test
    void withoutLogin_everyEndpointReturns401() throws Exception {
        mockMvc.perform(get("/api/apple-health")).andExpect(status().isUnauthorized());
        mockMvc.perform(post("/api/apple-health/token")).andExpect(status().isUnauthorized());
        mockMvc.perform(delete("/api/apple-health/token")).andExpect(status().isUnauthorized());

        verifyNoInteractions(tokenService);
    }
}
