package dev.eugenlinde.activitytracker.applehealth.controller;

import dev.eugenlinde.activitytracker.applehealth.dto.AppleHealthStatusResponse;
import dev.eugenlinde.activitytracker.applehealth.dto.AppleHealthTokenResponse;
import dev.eugenlinde.activitytracker.applehealth.service.AppleHealthTokenService;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.security.oauth2.jwt.Jwt;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import java.util.Objects;

@RestController
@RequestMapping("/api/apple-health")
public class AppleHealthController {
    private final AppleHealthTokenService tokenService;

    public AppleHealthController(AppleHealthTokenService tokenService) {
        this.tokenService = tokenService;
    }

    @GetMapping
    public ResponseEntity<AppleHealthStatusResponse> status(@AuthenticationPrincipal Jwt jwt) {
        return ResponseEntity.ok(tokenService.status(userId(jwt)));
    }

    @PostMapping("/token")
    public ResponseEntity<AppleHealthTokenResponse> createToken(@AuthenticationPrincipal Jwt jwt) {
        return ResponseEntity.status(HttpStatus.CREATED).body(tokenService.createOrReplace(userId(jwt)));
    }

    @DeleteMapping("/token")
    public ResponseEntity<Void> removeToken(@AuthenticationPrincipal Jwt jwt) {
        tokenService.remove(userId(jwt));
        return ResponseEntity.noContent().build();
    }

    private Long userId(Jwt jwt) {
        return Long.valueOf(Objects.requireNonNull(jwt.getSubject()));
    }
}
