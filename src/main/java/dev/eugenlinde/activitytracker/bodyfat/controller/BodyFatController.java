package dev.eugenlinde.activitytracker.bodyfat.controller;

import dev.eugenlinde.activitytracker.bodyfat.dto.BodyFatRequest;
import dev.eugenlinde.activitytracker.bodyfat.dto.BodyFatResponse;
import dev.eugenlinde.activitytracker.bodyfat.service.BodyFatService;
import jakarta.validation.Valid;
import org.springframework.format.annotation.DateTimeFormat;
import org.springframework.http.ResponseEntity;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.security.oauth2.jwt.Jwt;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

import java.time.LocalDate;
import java.util.List;

@RestController
@RequestMapping("/api/body-fat")
public class BodyFatController {
    private final BodyFatService bodyFatService;

    public BodyFatController(BodyFatService bodyFatService) {
        this.bodyFatService = bodyFatService;
    }

    @GetMapping
    public ResponseEntity<List<BodyFatResponse>> getBodyFat(
            @AuthenticationPrincipal Jwt jwt,
            @RequestParam(required = false) @DateTimeFormat(iso = DateTimeFormat.ISO.DATE) LocalDate from,
            @RequestParam(required = false) @DateTimeFormat(iso = DateTimeFormat.ISO.DATE) LocalDate to
    ) {
        return ResponseEntity.ok(bodyFatService.findAll(userId(jwt), from, to));
    }

    @GetMapping("/{date}")
    public ResponseEntity<BodyFatResponse> getBodyFatEntry(
            @PathVariable @DateTimeFormat(iso = DateTimeFormat.ISO.DATE) LocalDate date,
            @AuthenticationPrincipal Jwt jwt
    ) {
        return ResponseEntity.ok(bodyFatService.find(userId(jwt), date));
    }

    @PutMapping("/{date}")
    public ResponseEntity<BodyFatResponse> putBodyFat(
            @PathVariable @DateTimeFormat(iso = DateTimeFormat.ISO.DATE) LocalDate date,
            @RequestBody @Valid BodyFatRequest request,
            @AuthenticationPrincipal Jwt jwt
    ) {
        return ResponseEntity.ok(bodyFatService.upsert(userId(jwt), date, request.bodyFatPercent()));
    }

    @DeleteMapping("/{date}")
    public ResponseEntity<Void> deleteBodyFat(
            @PathVariable @DateTimeFormat(iso = DateTimeFormat.ISO.DATE) LocalDate date,
            @AuthenticationPrincipal Jwt jwt
    ) {
        bodyFatService.delete(userId(jwt), date);
        return ResponseEntity.noContent().build();
    }

    private Long userId(Jwt jwt) {
        return Long.valueOf(jwt.getSubject());
    }
}
