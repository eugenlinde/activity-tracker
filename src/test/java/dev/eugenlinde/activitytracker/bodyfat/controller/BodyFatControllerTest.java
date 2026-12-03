package dev.eugenlinde.activitytracker.bodyfat.controller;

import static org.mockito.Mockito.doThrow;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.verifyNoInteractions;
import static org.mockito.Mockito.when;
import static org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.jwt;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.delete;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.put;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.content;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import dev.eugenlinde.activitytracker.activity.ActivityRepository;
import dev.eugenlinde.activitytracker.bodyfat.dto.BodyFatResponse;
import dev.eugenlinde.activitytracker.bodyfat.service.BodyFatService;
import dev.eugenlinde.activitytracker.common.exception.BodyFatEntryNotFoundException;
import dev.eugenlinde.activitytracker.common.exception.InvalidEntryDateException;
import dev.eugenlinde.activitytracker.config.SecurityConfig;
import dev.eugenlinde.activitytracker.media.MediaRepository;
import dev.eugenlinde.activitytracker.share.ShareRepository;
import java.math.BigDecimal;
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

@WebMvcTest(BodyFatController.class)
@Import(SecurityConfig.class)
@ActiveProfiles("test")
class BodyFatControllerTest {
    private static final LocalDate DATE = LocalDate.parse("2026-11-30");

    @Autowired
    private MockMvc mockMvc;

    @MockitoBean
    private BodyFatService bodyFatService;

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
    void withoutLogin_everyEndpointReturns401() throws Exception {
        mockMvc.perform(get("/api/body-fat")).andExpect(status().isUnauthorized());
        mockMvc.perform(get("/api/body-fat/2026-11-30")).andExpect(status().isUnauthorized());
        mockMvc.perform(put("/api/body-fat/2026-11-30")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"bodyFatPercent\": 17.9}"))
                .andExpect(status().isUnauthorized());
        mockMvc.perform(delete("/api/body-fat/2026-11-30")).andExpect(status().isUnauthorized());

        verifyNoInteractions(bodyFatService);
    }

    @Test
    void getBodyFat_withoutRange_usesTheUserIdFromTheTokenSubject() throws Exception {
        when(bodyFatService.findAll(userId, null, null))
                .thenReturn(List.of(new BodyFatResponse(DATE, new BigDecimal("17.9"))));

        mockMvc.perform(get("/api/body-fat").with(authenticatedAs(userId)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.length()").value(1))
                .andExpect(jsonPath("$[0].date").value("2026-11-30"))
                .andExpect(jsonPath("$[0].bodyFatPercent").value(17.9));
    }

    @Test
    void getBodyFat_withRange_passesTheRange() throws Exception {
        when(bodyFatService.findAll(userId, LocalDate.parse("2026-08-01"), DATE))
                .thenReturn(List.of());

        mockMvc.perform(get("/api/body-fat?from=2026-08-01&to=2026-11-30").with(authenticatedAs(userId)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.length()").value(0));

        verify(bodyFatService).findAll(userId, LocalDate.parse("2026-08-01"), DATE);
    }

    @Test
    void getBodyFat_withMalformedDate_returns400() throws Exception {
        mockMvc.perform(get("/api/body-fat?from=yesterday").with(authenticatedAs(userId)))
                .andExpect(status().isBadRequest());

        verifyNoInteractions(bodyFatService);
    }

    @Test
    void getBodyFatEntry_whenItExists_returnsIt() throws Exception {
        when(bodyFatService.find(userId, DATE)).thenReturn(new BodyFatResponse(DATE, new BigDecimal("17.9")));

        mockMvc.perform(get("/api/body-fat/2026-11-30").with(authenticatedAs(userId)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.bodyFatPercent").value(17.9));
    }

    @Test
    void getBodyFatEntry_whenNoEntry_returns404WithTheMessage() throws Exception {
        when(bodyFatService.find(userId, DATE)).thenThrow(new BodyFatEntryNotFoundException());

        mockMvc.perform(get("/api/body-fat/2026-11-30").with(authenticatedAs(userId)))
                .andExpect(status().isNotFound())
                .andExpect(content().string("Body fat entry not found"));
    }

    @Test
    void putBodyFat_withValidBody_returnsTheSavedEntry() throws Exception {
        when(bodyFatService.upsert(userId, DATE, new BigDecimal("17.9")))
                .thenReturn(new BodyFatResponse(DATE, new BigDecimal("17.9")));

        mockMvc.perform(put("/api/body-fat/2026-11-30")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"bodyFatPercent\": 17.9}"))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.date").value("2026-11-30"))
                .andExpect(jsonPath("$.bodyFatPercent").value(17.9));
    }

    @ParameterizedTest
    @ValueSource(strings = {"3.0", "60.0", "18"})
    void putBodyFat_atTheEdgesOfTheAllowedRange_isAccepted(String percent) throws Exception {
        when(bodyFatService.upsert(userId, DATE, new BigDecimal(percent)))
                .thenReturn(new BodyFatResponse(DATE, new BigDecimal(percent)));

        mockMvc.perform(put("/api/body-fat/2026-11-30")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"bodyFatPercent\": " + percent + "}"))
                .andExpect(status().isOk());
    }

    @ParameterizedTest
    @ValueSource(
            strings = {
                "{}",
                "{\"bodyFatPercent\": null}",
                "{\"bodyFatPercent\": 2.9}",
                "{\"bodyFatPercent\": 60.1}",
                "{\"bodyFatPercent\": 17.95}",
                "{\"bodyFatPercent\": -5}",
                "{\"bodyFatPercent\": \"high\"}"
            })
    void putBodyFat_withInvalidBody_returns400AndSavesNothing(String body) throws Exception {
        mockMvc.perform(put("/api/body-fat/2026-11-30")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(body))
                .andExpect(status().isBadRequest());

        verifyNoInteractions(bodyFatService);
    }

    @Test
    void putBodyFat_whenServiceRejectsTheDate_returns400WithTheMessage() throws Exception {
        when(bodyFatService.upsert(userId, DATE, new BigDecimal("17.9"))).thenThrow(new InvalidEntryDateException());

        mockMvc.perform(put("/api/body-fat/2026-11-30")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"bodyFatPercent\": 17.9}"))
                .andExpect(status().isBadRequest())
                .andExpect(content().string("Entry date cannot be in the future"));
    }

    @Test
    void putBodyFat_withMalformedDateInPath_returns400() throws Exception {
        mockMvc.perform(put("/api/body-fat/30-11-2026")
                        .with(authenticatedAs(userId))
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"bodyFatPercent\": 17.9}"))
                .andExpect(status().isBadRequest());

        verifyNoInteractions(bodyFatService);
    }

    @Test
    void deleteBodyFat_whenItExists_returns204() throws Exception {
        mockMvc.perform(delete("/api/body-fat/2026-11-30").with(authenticatedAs(userId)))
                .andExpect(status().isNoContent());

        verify(bodyFatService).delete(userId, DATE);
    }

    @Test
    void deleteBodyFat_whenNoEntry_returns404() throws Exception {
        doThrow(new BodyFatEntryNotFoundException()).when(bodyFatService).delete(userId, DATE);

        mockMvc.perform(delete("/api/body-fat/2026-11-30").with(authenticatedAs(userId)))
                .andExpect(status().isNotFound());
    }
}
