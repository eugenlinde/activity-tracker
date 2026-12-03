package dev.eugenlinde.activitytracker.demo;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.delete;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.multipart;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.put;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import dev.eugenlinde.activitytracker.TestcontainersConfiguration;
import dev.eugenlinde.activitytracker.demo.service.DemoDataService;
import dev.eugenlinde.activitytracker.user.UserRepository;
import dev.eugenlinde.activitytracker.user.model.User;
import java.time.Duration;
import java.util.List;
import javax.sql.DataSource;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.webmvc.test.autoconfigure.AutoConfigureMockMvc;
import org.springframework.context.annotation.Import;
import org.springframework.http.MediaType;
import org.springframework.mock.web.MockMultipartFile;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.security.oauth2.jwt.Jwt;
import org.springframework.security.oauth2.jwt.JwtDecoder;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.test.web.servlet.request.MockHttpServletRequestBuilder;
import tools.jackson.databind.ObjectMapper;

@SpringBootTest
@AutoConfigureMockMvc
@Import(TestcontainersConfiguration.class)
@ActiveProfiles("test")
class DemoAccessTest {
    private static final String NORMAL_EMAIL = "demo-access-normal@example.com";
    private static final String NORMAL_PASSWORD = "correct-horse";
    private static final String DAY = "2026-11-10";
    private static final String ACTIVITY_JSON =
            "{\"activityType\":\"RUNNING\",\"startedAt\":\"2026-11-10T08:00:00Z\",\"notes\":\"%s\"}";

    @Autowired
    private MockMvc mockMvc;

    @Autowired
    private ObjectMapper objectMapper;

    @Autowired
    private DemoDataService demoDataService;

    @Autowired
    private UserRepository userRepository;

    @Autowired
    private PasswordEncoder passwordEncoder;

    @Autowired
    private DataSource dataSource;

    @Autowired
    private JwtDecoder jwtDecoder;

    @BeforeEach
    void clean() {
        DemoTestCleanup.deleteUsersWithAllTheirRows(dataSource, DemoDataService.DEMO_EMAIL, NORMAL_EMAIL);
    }

    @AfterEach
    void cleanUp() {
        DemoTestCleanup.deleteUsersWithAllTheirRows(dataSource, DemoDataService.DEMO_EMAIL, NORMAL_EMAIL);
    }

    @Test
    void demoEndpoint_returnsATokenForTheDemoUserOnly() throws Exception {
        demoDataService.reset();
        User demo = userRepository.findByEmail(DemoDataService.DEMO_EMAIL).orElseThrow();

        String token = demoToken();

        Jwt jwt = jwtDecoder.decode(token);
        assertEquals(String.valueOf(demo.getId()), jwt.getSubject());
        assertEquals(List.of("DEMO"), jwt.getClaimAsStringList("authorities"));
        assertEquals(Duration.ofHours(2), Duration.between(jwt.getIssuedAt(), jwt.getExpiresAt()));
    }

    @Test
    void demoEndpoint_responseCarriesTheDemoRole() throws Exception {
        demoDataService.reset();

        mockMvc.perform(post("/api/auth/demo"))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.role").value("DEMO"));
    }

    @Test
    void demoEndpoint_withoutADemoUser_returns404() throws Exception {
        mockMvc.perform(post("/api/auth/demo")).andExpect(status().isNotFound());
    }

    @Test
    void demoEndpoint_whenTheDemoEmailBelongsToARegularUser_returns404WithoutToken() throws Exception {
        saveUser(DemoDataService.DEMO_EMAIL);

        String body = mockMvc.perform(post("/api/auth/demo"))
                .andExpect(status().isNotFound())
                .andReturn()
                .getResponse()
                .getContentAsString();

        assertEquals("Demo is not available", body);
    }

    @Test
    void demoEndpoint_whenTheDemoUserIsDisabled_returns404() throws Exception {
        demoDataService.reset();
        User demo = userRepository.findByEmail(DemoDataService.DEMO_EMAIL).orElseThrow();
        demo.setEnabled(false);
        userRepository.save(demo);

        mockMvc.perform(post("/api/auth/demo")).andExpect(status().isNotFound());
    }

    @Test
    void login_asTheDemoUser_returns401ForAnyPassword() throws Exception {
        demoDataService.reset();

        mockMvc.perform(loginRequest(DemoDataService.DEMO_EMAIL, "demo-password"))
                .andExpect(status().isUnauthorized());
        mockMvc.perform(loginRequest(DemoDataService.DEMO_EMAIL, "password")).andExpect(status().isUnauthorized());
    }

    @Test
    void demoToken_readsAndWritesItsOwnData() throws Exception {
        String token = demoToken();

        mockMvc.perform(get("/api/activities").header("Authorization", bearer(token)))
                .andExpect(status().isOk());
        mockMvc.perform(get("/api/weights").param("from", DAY).param("to", DAY).header("Authorization", bearer(token)))
                .andExpect(status().isOk());
        mockMvc.perform(get("/api/steps/goal").header("Authorization", bearer(token)))
                .andExpect(status().isOk());

        mockMvc.perform(json(put("/api/weights/" + DAY), "{\"weightKg\":81.5}", token))
                .andExpect(status().isOk());
        mockMvc.perform(get("/api/weights/" + DAY).header("Authorization", bearer(token)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.weightKg").value(81.5));

        String created = mockMvc.perform(json(post("/api/activities"), activity("demo run"), token))
                .andExpect(status().isCreated())
                .andReturn()
                .getResponse()
                .getContentAsString();
        long activityId = objectMapper.readTree(created).get("id").asLong();
        mockMvc.perform(get("/api/activities/" + activityId).header("Authorization", bearer(token)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.notes").value("demo run"));

        mockMvc.perform(json(put("/api/diet/" + DAY), "{\"status\":\"MORE\",\"comment\":\"pizza\"}", token))
                .andExpect(status().isOk());
        mockMvc.perform(get("/api/diet").param("from", DAY).param("to", DAY).header("Authorization", bearer(token)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$[0].comment").value("pizza"));

        mockMvc.perform(json(put("/api/steps/goal"), "{\"goal\":9000}", token)).andExpect(status().isOk());
        mockMvc.perform(get("/api/steps/goal").header("Authorization", bearer(token)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.goal").value(9000));
    }

    @Test
    void demoToken_isRefusedOnImportGarminAppleHealthSharesAndMediaUpload() throws Exception {
        String token = demoToken();
        String created = mockMvc.perform(json(post("/api/activities"), activity("own"), token))
                .andExpect(status().isCreated())
                .andReturn()
                .getResponse()
                .getContentAsString();
        long activityId = objectMapper.readTree(created).get("id").asLong();

        mockMvc.perform(multipart("/api/imports/preview")
                        .file(new MockMultipartFile("file", "a.csv", "text/csv", "a,b\n".getBytes()))
                        .header("Authorization", bearer(token)))
                .andExpect(status().isForbidden());
        mockMvc.perform(json(post("/api/imports/confirm"), "{}", token)).andExpect(status().isForbidden());
        mockMvc.perform(get("/api/garmin").header("Authorization", bearer(token)))
                .andExpect(status().isForbidden());
        mockMvc.perform(json(post("/api/garmin"), "{}", token)).andExpect(status().isForbidden());
        mockMvc.perform(get("/api/apple-health").header("Authorization", bearer(token)))
                .andExpect(status().isForbidden());
        mockMvc.perform(post("/api/apple-health/token").header("Authorization", bearer(token)))
                .andExpect(status().isForbidden());
        mockMvc.perform(get("/api/shares").header("Authorization", bearer(token)))
                .andExpect(status().isForbidden());
        mockMvc.perform(json(post("/api/shares"), "{}", token)).andExpect(status().isForbidden());
        mockMvc.perform(get("/api/shares/received").header("Authorization", bearer(token)))
                .andExpect(status().isForbidden());
        mockMvc.perform(multipart("/api/activities/" + activityId + "/media")
                        .file(new MockMultipartFile("file", "a.jpg", "image/jpeg", new byte[] {1, 2, 3}))
                        .header("Authorization", bearer(token)))
                .andExpect(status().isForbidden());
    }

    @Test
    void demoToken_cannotSeeOrChangeAnotherUsersData() throws Exception {
        User normal = saveUser(NORMAL_EMAIL);
        String normalToken = normalToken();
        String created = mockMvc.perform(json(post("/api/activities"), activity("mine"), normalToken))
                .andExpect(status().isCreated())
                .andReturn()
                .getResponse()
                .getContentAsString();
        long activityId = objectMapper.readTree(created).get("id").asLong();
        mockMvc.perform(json(put("/api/weights/" + DAY), "{\"weightKg\":70.0}", normalToken))
                .andExpect(status().isOk());
        mockMvc.perform(json(put("/api/diet/" + DAY), "{\"status\":\"ON_PLAN\",\"comment\":\"mine\"}", normalToken))
                .andExpect(status().isOk());
        String token = demoToken();

        mockMvc.perform(get("/api/activities/" + activityId).header("Authorization", bearer(token)))
                .andExpect(status().isNotFound());
        mockMvc.perform(json(put("/api/activities/" + activityId), activity("hacked"), token))
                .andExpect(status().isNotFound());
        mockMvc.perform(delete("/api/activities/" + activityId).header("Authorization", bearer(token)))
                .andExpect(status().isNotFound());
        mockMvc.perform(get("/api/activities")
                        .param("ownerId", String.valueOf(normal.getId()))
                        .header("Authorization", bearer(token)))
                .andExpect(status().isForbidden());

        mockMvc.perform(json(put("/api/weights/" + DAY), "{\"weightKg\":99.0}", token))
                .andExpect(status().isOk());
        mockMvc.perform(delete("/api/weights/" + DAY).header("Authorization", bearer(token)))
                .andExpect(status().isNoContent());
        mockMvc.perform(json(put("/api/diet/" + DAY), "{\"status\":\"MORE\",\"comment\":\"hacked\"}", token))
                .andExpect(status().isOk());
        mockMvc.perform(delete("/api/diet/" + DAY).header("Authorization", bearer(token)))
                .andExpect(status().isNoContent());

        mockMvc.perform(get("/api/activities/" + activityId).header("Authorization", bearer(normalToken)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.notes").value("mine"));
        mockMvc.perform(get("/api/weights/" + DAY).header("Authorization", bearer(normalToken)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.weightKg").value(70.0));
        mockMvc.perform(get("/api/diet")
                        .param("from", DAY)
                        .param("to", DAY)
                        .header("Authorization", bearer(normalToken)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$[0].comment").value("mine"))
                .andExpect(jsonPath("$[0].status").value("ON_PLAN"));

        mockMvc.perform(get("/api/activities").header("Authorization", bearer(token)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$[?(@.id == " + activityId + ")]").isEmpty())
                .andExpect(jsonPath("$[?(@.ownerId == " + normal.getId() + ")]").isEmpty());
        mockMvc.perform(get("/api/weights").param("from", DAY).param("to", DAY).header("Authorization", bearer(token)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$").isEmpty());
        mockMvc.perform(get("/api/diet").param("from", DAY).param("to", DAY).header("Authorization", bearer(token)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$").isEmpty());
    }

    @Test
    void regularUser_stillReachesEverything() throws Exception {
        saveUser(NORMAL_EMAIL);
        String token = normalToken();

        mockMvc.perform(get("/api/activities").header("Authorization", bearer(token)))
                .andExpect(status().isOk());
        mockMvc.perform(get("/api/shares").header("Authorization", bearer(token)))
                .andExpect(status().isOk());
        mockMvc.perform(get("/api/garmin").header("Authorization", bearer(token)))
                .andExpect(status().isOk());
        mockMvc.perform(get("/api/apple-health").header("Authorization", bearer(token)))
                .andExpect(status().isOk());

        String created = mockMvc.perform(json(post("/api/activities"), activity("upload"), token))
                .andExpect(status().isCreated())
                .andReturn()
                .getResponse()
                .getContentAsString();
        long activityId = objectMapper.readTree(created).get("id").asLong();
        mockMvc.perform(multipart("/api/activities/" + activityId + "/media")
                        .file(new MockMultipartFile("file", "a.jpg", "image/jpeg", new byte[] {1, 2, 3}))
                        .header("Authorization", bearer(token)))
                .andExpect(status().isCreated());
    }

    @Test
    void withoutAToken_theApiStaysClosed() throws Exception {
        mockMvc.perform(get("/api/activities")).andExpect(status().isUnauthorized());
    }

    private User saveUser(String email) {
        User user = new User();
        user.setEmail(email);
        user.setPassword(passwordEncoder.encode(NORMAL_PASSWORD));
        user.setFirstName("Ann");
        user.setLastName("Lee");
        user.setEnabled(true);
        return userRepository.save(user);
    }

    private String normalToken() throws Exception {
        String body = mockMvc.perform(loginRequest(NORMAL_EMAIL, NORMAL_PASSWORD))
                .andExpect(status().isOk())
                .andReturn()
                .getResponse()
                .getContentAsString();
        return objectMapper.readTree(body).get("token").asText();
    }

    private String demoToken() throws Exception {
        if (userRepository.findByEmail(DemoDataService.DEMO_EMAIL).isEmpty()) {
            demoDataService.reset();
        }
        String body = mockMvc.perform(post("/api/auth/demo"))
                .andExpect(status().isOk())
                .andReturn()
                .getResponse()
                .getContentAsString();
        return objectMapper.readTree(body).get("token").asText();
    }

    private String activity(String notes) {
        return ACTIVITY_JSON.formatted(notes);
    }

    private String bearer(String token) {
        return "Bearer " + token;
    }

    private MockHttpServletRequestBuilder json(MockHttpServletRequestBuilder builder, String body, String token) {
        return builder.header("Authorization", bearer(token))
                .contentType(MediaType.APPLICATION_JSON)
                .content(body);
    }

    private MockHttpServletRequestBuilder loginRequest(String email, String password) {
        return post("/api/auth/login")
                .contentType(MediaType.APPLICATION_JSON)
                .content("{\"email\":\"" + email + "\",\"password\":\"" + password + "\"}");
    }
}
