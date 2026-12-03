package dev.eugenlinde.activitytracker.share.controller;

import static org.hamcrest.Matchers.containsString;
import static org.hamcrest.Matchers.not;
import static org.mockito.Mockito.*;
import static org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.jwt;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.*;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.*;

import dev.eugenlinde.activitytracker.activity.ActivityRepository;
import dev.eugenlinde.activitytracker.common.exception.SelfShareException;
import dev.eugenlinde.activitytracker.common.exception.ShareExistsException;
import dev.eugenlinde.activitytracker.common.exception.ShareNotFoundException;
import dev.eugenlinde.activitytracker.common.exception.ViewerNotAllowedException;
import dev.eugenlinde.activitytracker.config.SecurityConfig;
import dev.eugenlinde.activitytracker.media.MediaRepository;
import dev.eugenlinde.activitytracker.share.ShareRepository;
import dev.eugenlinde.activitytracker.share.dto.ShareCreatedResponse;
import dev.eugenlinde.activitytracker.share.dto.ShareResponse;
import dev.eugenlinde.activitytracker.share.service.ShareService;
import java.util.List;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest;
import org.springframework.context.annotation.Import;
import org.springframework.dao.DataIntegrityViolationException;
import org.springframework.http.MediaType;
import org.springframework.security.core.authority.SimpleGrantedAuthority;
import org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.JwtRequestPostProcessor;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;

@WebMvcTest(ShareController.class)
@Import(SecurityConfig.class)
@ActiveProfiles("test")
class ShareControllerTest {
    private final Long userId = 1L;
    private final String validBody = "{\"email\":\"viewer@example.com\"}";

    @Autowired
    private MockMvc mockMvc;

    @MockitoBean
    private ShareService shareService;

    @MockitoBean
    private ShareRepository shareRepository;

    @MockitoBean
    private MediaRepository mediaRepository;

    @MockitoBean
    private ActivityRepository activityRepository;

    private static JwtRequestPostProcessor authenticatedAs(Long userId) {
        return authenticatedAs(userId, "ROLE_USER");
    }

    private static JwtRequestPostProcessor authenticatedAs(Long userId, String role) {
        return jwt().jwt(builder -> builder.subject(String.valueOf(userId)))
                .authorities(new SimpleGrantedAuthority(role));
    }

    @Test
    void createShare_whenValid_returns201WithPasswordAndPassesTokenSubject() throws Exception {
        when(shareService.create(userId, "viewer@example.com", "Coach Mari"))
                .thenReturn(new ShareCreatedResponse(10L, "viewer@example.com", "Coach Mari", "abcdefghij0123456789"));

        mockMvc.perform(post("/api/shares")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"email\":\"viewer@example.com\",\"name\":\"Coach Mari\"}"))
                .andExpect(status().isCreated())
                .andExpect(jsonPath("$.id").value(10))
                .andExpect(jsonPath("$.email").value("viewer@example.com"))
                .andExpect(jsonPath("$.name").value("Coach Mari"))
                .andExpect(jsonPath("$.password").value("abcdefghij0123456789"));

        verify(shareService).create(userId, "viewer@example.com", "Coach Mari");
    }

    @Test
    void createShare_whenExistingViewer_returnsNullPassword() throws Exception {
        when(shareService.create(userId, "viewer@example.com", null))
                .thenReturn(new ShareCreatedResponse(10L, "viewer@example.com", null, null));

        mockMvc.perform(post("/api/shares")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(validBody))
                .andExpect(status().isCreated())
                .andExpect(jsonPath("$.password").value((Object) null))
                .andExpect(jsonPath("$.name").value((Object) null));
    }

    @Test
    void createShare_whenAddressHasCapitalsAndSpaces_passesNormalisedAddress() throws Exception {
        when(shareService.create(userId, "viewer@example.com", null))
                .thenReturn(new ShareCreatedResponse(10L, "viewer@example.com", null, "pw"));

        mockMvc.perform(post("/api/shares")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"email\":\" Viewer@Example.com \"}"))
                .andExpect(status().isCreated());

        verify(shareService).create(userId, "viewer@example.com", null);
    }

    @Test
    void createShare_whenEmailInvalid_returns400AndSkipsService() throws Exception {
        mockMvc.perform(post("/api/shares")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"email\":\"not-an-email\"}"))
                .andExpect(status().isBadRequest())
                .andExpect(jsonPath("$.email").exists());

        verifyNoInteractions(shareService);
    }

    @Test
    void createShare_whenNameLongerThan100_returns400AndSkipsService() throws Exception {
        String name = "x".repeat(101);

        mockMvc.perform(post("/api/shares")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"email\":\"viewer@example.com\",\"name\":\"" + name + "\"}"))
                .andExpect(status().isBadRequest())
                .andExpect(jsonPath("$.name").exists());

        verifyNoInteractions(shareService);
    }

    @Test
    void createShare_whenViewerNotAllowed_returns400WithMessage() throws Exception {
        doThrow(new ViewerNotAllowedException()).when(shareService).create(userId, "viewer@example.com", null);

        mockMvc.perform(post("/api/shares")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(validBody))
                .andExpect(status().isBadRequest())
                .andExpect(content().string("This address belongs to an account that cannot be a viewer"));
    }

    @Test
    void createShare_whenSelfShare_returns400() throws Exception {
        doThrow(new SelfShareException()).when(shareService).create(userId, "viewer@example.com", null);

        mockMvc.perform(post("/api/shares")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(validBody))
                .andExpect(status().isBadRequest());
    }

    @Test
    void createShare_whenDuplicate_returns409() throws Exception {
        doThrow(new ShareExistsException()).when(shareService).create(userId, "viewer@example.com", null);

        mockMvc.perform(post("/api/shares")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(validBody))
                .andExpect(status().isConflict())
                .andExpect(content().string("Share already exists"));
    }

    @Test
    void createShare_whenConstraintViolated_returns409WithoutLeakingSql() throws Exception {
        doThrow(new DataIntegrityViolationException(
                        "duplicate key value violates unique constraint \"uq_shares_active_pair\""))
                .when(shareService)
                .create(userId, "viewer@example.com", null);

        mockMvc.perform(post("/api/shares")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(validBody))
                .andExpect(status().isConflict())
                .andExpect(content().string(not(containsString("uq_shares"))));
    }

    @Test
    void createShare_withoutToken_returns401() throws Exception {
        mockMvc.perform(post("/api/shares")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(validBody))
                .andExpect(status().isUnauthorized());

        verifyNoInteractions(shareService);
    }

    @Test
    void getShares_returnsCallersShares() throws Exception {
        when(shareService.getUserShares(userId))
                .thenReturn(List.of(new ShareResponse(10L, userId, "viewer@example.com", "Coach Mari")));

        mockMvc.perform(get("/api/shares").with(authenticatedAs(userId)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$[0].id").value(10))
                .andExpect(jsonPath("$[0].email").value("viewer@example.com"))
                .andExpect(jsonPath("$[0].name").value("Coach Mari"));
    }

    @Test
    void getReceivedShares_returnsSharesForCaller() throws Exception {
        when(shareService.getUserReceivedShares(userId))
                .thenReturn(List.of(new ShareResponse(10L, 5L, "owner@example.com", null)));

        mockMvc.perform(get("/api/shares/received").with(authenticatedAs(userId)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$[0].ownerId").value(5));
    }

    @Test
    void deleteShare_whenOwned_returns204() throws Exception {
        mockMvc.perform(delete("/api/shares/10").with(authenticatedAs(userId))).andExpect(status().isNoContent());

        verify(shareService).deleteById(10L, userId);
    }

    @Test
    void deleteShare_whenNotOwned_returns404() throws Exception {
        doThrow(new ShareNotFoundException()).when(shareService).deleteById(10L, userId);

        mockMvc.perform(delete("/api/shares/10").with(authenticatedAs(userId))).andExpect(status().isNotFound());
    }

    @Test
    void viewerToken_isRefusedOnCreateListAndDelete() throws Exception {
        mockMvc.perform(post("/api/shares")
                        .with(authenticatedAs(userId, "ROLE_VIEWER"))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(validBody))
                .andExpect(status().isForbidden());
        mockMvc.perform(get("/api/shares").with(authenticatedAs(userId, "ROLE_VIEWER")))
                .andExpect(status().isForbidden());
        mockMvc.perform(delete("/api/shares/10").with(authenticatedAs(userId, "ROLE_VIEWER")))
                .andExpect(status().isForbidden());

        verifyNoInteractions(shareService);
    }

    @Test
    void viewerToken_mayReadReceivedShares() throws Exception {
        when(shareService.getUserReceivedShares(userId)).thenReturn(List.of());

        mockMvc.perform(get("/api/shares/received").with(authenticatedAs(userId, "ROLE_VIEWER")))
                .andExpect(status().isOk());
    }

    @Test
    void demoToken_isRefusedOnCreateAndReceived() throws Exception {
        mockMvc.perform(post("/api/shares")
                        .with(authenticatedAs(userId, "ROLE_DEMO"))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(validBody))
                .andExpect(status().isForbidden());
        mockMvc.perform(get("/api/shares/received").with(authenticatedAs(userId, "ROLE_DEMO")))
                .andExpect(status().isForbidden());

        verifyNoInteractions(shareService);
    }
}
