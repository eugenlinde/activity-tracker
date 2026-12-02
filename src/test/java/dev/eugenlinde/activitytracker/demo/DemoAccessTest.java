package dev.eugenlinde.activitytracker.demo;

import dev.eugenlinde.activitytracker.TestcontainersConfiguration;
import dev.eugenlinde.activitytracker.authentication.service.TokenService;
import dev.eugenlinde.activitytracker.demo.service.DemoDataService;
import dev.eugenlinde.activitytracker.user.UserRepository;
import dev.eugenlinde.activitytracker.user.model.SecurityUser;
import dev.eugenlinde.activitytracker.user.model.User;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.webmvc.test.autoconfigure.AutoConfigureMockMvc;
import org.springframework.context.annotation.Import;
import org.springframework.http.MediaType;
import org.springframework.security.authentication.UsernamePasswordAuthenticationToken;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.test.web.servlet.request.MockHttpServletRequestBuilder;
import tools.jackson.databind.ObjectMapper;

import javax.sql.DataSource;

import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.delete;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.put;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

@SpringBootTest
@AutoConfigureMockMvc
@Import(TestcontainersConfiguration.class)
@ActiveProfiles("test")
class DemoAccessTest {
    private static final String NORMAL_EMAIL = "demo-access-normal@example.com";
    private static final String NORMAL_PASSWORD = "correct-horse";

    @Autowired
    private MockMvc mockMvc;
    @Autowired
    private ObjectMapper objectMapper;
    @Autowired
    private DemoDataService demoDataService;
    @Autowired
    private TokenService tokenService;
    @Autowired
    private UserRepository userRepository;
    @Autowired
    private PasswordEncoder passwordEncoder;
    @Autowired
    private DataSource dataSource;

    @AfterEach
    void cleanUp() {
        DemoTestCleanup.deleteUsersWithAllTheirRows(dataSource, DemoDataService.DEMO_EMAIL, NORMAL_EMAIL);
    }

    @Test
    void demoToken_isRefusedOnEveryApiEndpoint() throws Exception {
        String token = demoToken();

        mockMvc.perform(get("/api/activities").header("Authorization", "Bearer " + token))
                .andExpect(status().isForbidden());
        mockMvc.perform(get("/api/weights").header("Authorization", "Bearer " + token))
                .andExpect(status().isForbidden());
        mockMvc.perform(put("/api/weights/2026-12-01").header("Authorization", "Bearer " + token)
                        .contentType(MediaType.APPLICATION_JSON)
                        .content("{\"weightKg\":80.0}"))
                .andExpect(status().isForbidden());
        mockMvc.perform(delete("/api/activities/1").header("Authorization", "Bearer " + token))
                .andExpect(status().isForbidden());
    }

    @Test
    void login_asTheDemoUser_returns401ForAnyPassword() throws Exception {
        demoDataService.reset();

        mockMvc.perform(loginRequest(DemoDataService.DEMO_EMAIL, "demo-password")).andExpect(status().isUnauthorized());
        mockMvc.perform(loginRequest(DemoDataService.DEMO_EMAIL, "password")).andExpect(status().isUnauthorized());
    }

    @Test
    void regularUser_stillReachesTheApi() throws Exception {
        User user = new User();
        user.setEmail(NORMAL_EMAIL);
        user.setPassword(passwordEncoder.encode(NORMAL_PASSWORD));
        user.setFirstName("Ann");
        user.setLastName("Lee");
        user.setEnabled(true);
        userRepository.save(user);

        String body = mockMvc.perform(loginRequest(NORMAL_EMAIL, NORMAL_PASSWORD))
                .andExpect(status().isOk())
                .andReturn().getResponse().getContentAsString();
        String token = objectMapper.readTree(body).get("token").asText();

        mockMvc.perform(get("/api/activities").header("Authorization", "Bearer " + token))
                .andExpect(status().isOk());
    }

    private String demoToken() {
        demoDataService.reset();
        User demo = userRepository.findByEmail(DemoDataService.DEMO_EMAIL).orElseThrow();
        SecurityUser securityUser = new SecurityUser(demo);
        return tokenService.generateToken(
                UsernamePasswordAuthenticationToken.authenticated(securityUser, null, securityUser.getAuthorities()));
    }

    private MockHttpServletRequestBuilder loginRequest(String email, String password) {
        return post("/api/auth/login").contentType(MediaType.APPLICATION_JSON)
                .content("{\"email\":\"" + email + "\",\"password\":\"" + password + "\"}");
    }
}
