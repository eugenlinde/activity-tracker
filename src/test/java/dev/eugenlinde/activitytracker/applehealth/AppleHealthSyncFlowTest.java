package dev.eugenlinde.activitytracker.applehealth;

import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.delete;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.put;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.content;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import dev.eugenlinde.activitytracker.TestcontainersConfiguration;
import dev.eugenlinde.activitytracker.user.UserRepository;
import dev.eugenlinde.activitytracker.user.model.User;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.webmvc.test.autoconfigure.AutoConfigureMockMvc;
import org.springframework.context.annotation.Import;
import org.springframework.http.MediaType;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.test.web.servlet.ResultActions;
import org.springframework.transaction.annotation.Transactional;
import tools.jackson.databind.ObjectMapper;

@SpringBootTest
@AutoConfigureMockMvc
@Import(TestcontainersConfiguration.class)
@ActiveProfiles("test")
@Transactional
class AppleHealthSyncFlowTest {
    private static final String PASSWORD = "correct-horse";
    private static final String RANGE = "?from=2020-01-01&to=2100-01-01";
    private static final String BODY = "{\"weights\":["
            + "{\"date\":\"2026-01-15T07:30:00+01:00\",\"value\":73.94},"
            + "{\"date\":\"2026-01-16T07:30:00+01:00\",\"value\":\"74,2\"}],"
            + "\"bodyFat\":[{\"date\":\"2026-01-15T07:30:00+01:00\",\"value\":0.179},"
            + "{\"date\":\"2026-01-16T07:30:00+01:00\",\"value\":1.5}]}";

    @Autowired
    private MockMvc mockMvc;

    @Autowired
    private ObjectMapper objectMapper;

    @Autowired
    private UserRepository userRepository;

    @Autowired
    private PasswordEncoder passwordEncoder;

    private String loginToken(String email) throws Exception {
        User user = new User();
        user.setEmail(email);
        user.setPassword(passwordEncoder.encode(PASSWORD));
        user.setFirstName("Ann");
        user.setLastName("Lee");
        user.setEnabled(true);
        userRepository.save(user);
        String body = mockMvc.perform(post("/api/auth/login")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"email\":\"" + email + "\",\"password\":\"" + PASSWORD + "\"}"))
                .andExpect(status().isOk())
                .andReturn()
                .getResponse()
                .getContentAsString();
        return objectMapper.readTree(body).get("token").asText();
    }

    private String createSyncToken(String loginToken) throws Exception {
        String body = mockMvc.perform(post("/api/apple-health/token").header("Authorization", "Bearer " + loginToken))
                .andExpect(status().isCreated())
                .andReturn()
                .getResponse()
                .getContentAsString();
        return objectMapper.readTree(body).get("token").asText();
    }

    private ResultActions sync(String token, String body) throws Exception {
        return mockMvc.perform(post("/api/apple-health/sync")
                .header("Authorization", "Bearer " + token)
                .contentType(MediaType.APPLICATION_JSON)
                .content(body));
    }

    private ResultActions getAs(String loginToken, String path) throws Exception {
        return mockMvc.perform(get(path).header("Authorization", "Bearer " + loginToken));
    }

    @Test
    void sync_storesWeightAndBodyFatAndAnswersWithTheCounts() throws Exception {
        String login = loginToken("health-flow@example.com");
        String syncToken = createSyncToken(login);

        sync(syncToken, BODY)
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.weights.saved").value(2))
                .andExpect(jsonPath("$.weights.unchanged").value(0))
                .andExpect(jsonPath("$.weights.skipped").value(0))
                .andExpect(jsonPath("$.bodyFat.saved").value(1))
                .andExpect(jsonPath("$.bodyFat.skipped").value(1));

        getAs(login, "/api/weights" + RANGE)
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.length()").value(2))
                .andExpect(jsonPath("$[0].date").value("2026-01-15"))
                .andExpect(jsonPath("$[0].weightKg").value(73.9))
                .andExpect(jsonPath("$[1].date").value("2026-01-16"))
                .andExpect(jsonPath("$[1].weightKg").value(74.2));
        getAs(login, "/api/body-fat" + RANGE)
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.length()").value(1))
                .andExpect(jsonPath("$[0].date").value("2026-01-15"))
                .andExpect(jsonPath("$[0].bodyFatPercent").value(17.9));
    }

    @Test
    void sync_recordsTheLastSyncShownByTheStatus() throws Exception {
        String login = loginToken("health-status@example.com");
        String syncToken = createSyncToken(login);

        getAs(login, "/api/apple-health")
                .andExpect(jsonPath("$.tokenExists").value(true))
                .andExpect(jsonPath("$.lastSync").doesNotExist());

        sync(syncToken, BODY).andExpect(status().isOk());

        getAs(login, "/api/apple-health")
                .andExpect(jsonPath("$.lastSync.weights.saved").value(2))
                .andExpect(jsonPath("$.lastSync.bodyFat.saved").value(1))
                .andExpect(jsonPath("$.lastSync.bodyFat.skipped").value(1));
    }

    @Test
    void sync_twiceWithTheSameData_countsEverythingAsUnchanged() throws Exception {
        String login = loginToken("health-twice@example.com");
        String syncToken = createSyncToken(login);
        sync(syncToken, BODY).andExpect(status().isOk());

        sync(syncToken, BODY)
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.weights.saved").value(0))
                .andExpect(jsonPath("$.weights.unchanged").value(2))
                .andExpect(jsonPath("$.bodyFat.saved").value(0))
                .andExpect(jsonPath("$.bodyFat.unchanged").value(1));
    }

    @Test
    void sync_neverOverwritesAHandTypedDay_butRefreshesASyncedOne() throws Exception {
        String login = loginToken("health-manual@example.com");
        String syncToken = createSyncToken(login);
        mockMvc.perform(put("/api/weights/2026-01-15")
                        .header("Authorization", "Bearer " + login)
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"weightKg\": 80.0}"))
                .andExpect(status().isOk());

        sync(syncToken, BODY)
                .andExpect(jsonPath("$.weights.saved").value(1))
                .andExpect(jsonPath("$.weights.unchanged").value(1));

        getAs(login, "/api/weights/2026-01-15").andExpect(jsonPath("$.weightKg").value(80.0));

        sync(syncToken, "{\"weights\":[{\"date\":\"2026-01-16\",\"value\":75.5}]}")
                .andExpect(jsonPath("$.weights.saved").value(1));
        getAs(login, "/api/weights/2026-01-16").andExpect(jsonPath("$.weightKg").value(75.5));
    }

    @Test
    void sync_afterAHandEditOfASyncedDay_keepsTheHandTypedValue() throws Exception {
        String login = loginToken("health-edit@example.com");
        String syncToken = createSyncToken(login);
        sync(syncToken, BODY).andExpect(status().isOk());
        mockMvc.perform(put("/api/weights/2026-01-16")
                        .header("Authorization", "Bearer " + login)
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"weightKg\": 70.0}"))
                .andExpect(status().isOk());

        sync(syncToken, BODY).andExpect(jsonPath("$.weights.unchanged").value(2));

        getAs(login, "/api/weights/2026-01-16").andExpect(jsonPath("$.weightKg").value(70.0));
    }

    @Test
    void sync_withoutAHeader_returns401() throws Exception {
        mockMvc.perform(post("/api/apple-health/sync")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(BODY))
                .andExpect(status().isUnauthorized())
                .andExpect(content().string("Unauthorized"));
    }

    @Test
    void sync_withAWrongToken_returns401() throws Exception {
        sync("not-a-token", BODY).andExpect(status().isUnauthorized());
    }

    @Test
    void sync_withTheLoginToken_returns401() throws Exception {
        String login = loginToken("health-login@example.com");
        createSyncToken(login);

        sync(login, BODY).andExpect(status().isUnauthorized());
    }

    @Test
    void sync_withAnUnreadableBody_returns400_andAnOverlongOneToo() throws Exception {
        String login = loginToken("health-bad@example.com");
        String syncToken = createSyncToken(login);
        StringBuilder many = new StringBuilder("{\"weights\":[");
        for (int index = 0; index < 1001; index++) {
            many.append(index == 0 ? "" : ",").append("{\"date\":\"2026-01-15\",\"value\":80}");
        }
        many.append("]}");

        sync(syncToken, "not json")
                .andExpect(status().isBadRequest())
                .andExpect(content().string("Sync body is not readable"));
        sync(syncToken, many.toString())
                .andExpect(status().isBadRequest())
                .andExpect(content().string("A sync carries at most 1000 entries"));

        getAs(login, "/api/weights" + RANGE).andExpect(jsonPath("$.length()").value(0));
        getAs(login, "/api/apple-health").andExpect(jsonPath("$.lastSync").doesNotExist());
    }

    @Test
    void syncToken_onAnotherEndpoint_returns401() throws Exception {
        String login = loginToken("health-other@example.com");
        String syncToken = createSyncToken(login);

        getAs(syncToken, "/api/weights" + RANGE).andExpect(status().isUnauthorized());
        getAs(syncToken, "/api/apple-health").andExpect(status().isUnauthorized());
    }

    @Test
    void replace_killsTheOldToken_andTheNewOneWorks() throws Exception {
        String login = loginToken("health-replace@example.com");
        String oldToken = createSyncToken(login);
        sync(oldToken, BODY).andExpect(status().isOk());

        String newToken = createSyncToken(login);

        sync(oldToken, BODY).andExpect(status().isUnauthorized());
        sync(newToken, BODY).andExpect(status().isOk());
        getAs(login, "/api/apple-health").andExpect(jsonPath("$.lastSync").exists());
    }

    @Test
    void remove_killsTheToken_andKeepsTheSyncedData() throws Exception {
        String login = loginToken("health-remove@example.com");
        String syncToken = createSyncToken(login);
        sync(syncToken, BODY).andExpect(status().isOk());

        mockMvc.perform(delete("/api/apple-health/token").header("Authorization", "Bearer " + login))
                .andExpect(status().isNoContent());

        sync(syncToken, BODY).andExpect(status().isUnauthorized());
        getAs(login, "/api/weights" + RANGE).andExpect(jsonPath("$.length()").value(2));
        getAs(login, "/api/body-fat" + RANGE).andExpect(jsonPath("$.length()").value(1));
        getAs(login, "/api/apple-health")
                .andExpect(jsonPath("$.tokenExists").value(false))
                .andExpect(jsonPath("$.lastSync").doesNotExist());
        mockMvc.perform(delete("/api/apple-health/token").header("Authorization", "Bearer " + login))
                .andExpect(status().isNotFound())
                .andExpect(content().string("Sync token not found"));
    }

    @Test
    void anotherUser_neverSeesTheSyncedData() throws Exception {
        String login = loginToken("health-owner@example.com");
        String syncToken = createSyncToken(login);
        sync(syncToken, BODY).andExpect(status().isOk());
        String other = loginToken("health-other-user@example.com");

        getAs(other, "/api/weights" + RANGE).andExpect(jsonPath("$.length()").value(0));
        getAs(other, "/api/body-fat" + RANGE).andExpect(jsonPath("$.length()").value(0));
        getAs(other, "/api/body-fat/2026-01-15").andExpect(status().isNotFound());
        getAs(other, "/api/apple-health").andExpect(jsonPath("$.tokenExists").value(false));
    }
}
