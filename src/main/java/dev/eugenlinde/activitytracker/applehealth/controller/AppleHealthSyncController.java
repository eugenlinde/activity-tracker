package dev.eugenlinde.activitytracker.applehealth.controller;

import dev.eugenlinde.activitytracker.applehealth.dto.AppleHealthSyncResponse;
import dev.eugenlinde.activitytracker.applehealth.service.AppleHealthSyncService;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestHeader;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api/apple-health/sync")
public class AppleHealthSyncController {
    private final AppleHealthSyncService syncService;

    public AppleHealthSyncController(AppleHealthSyncService syncService) {
        this.syncService = syncService;
    }

    @PostMapping
    public ResponseEntity<AppleHealthSyncResponse> sync(
            @RequestHeader(value = "Authorization", required = false) String authorization,
            @RequestBody(required = false) String body
    ) {
        return ResponseEntity.ok(syncService.sync(authorization, body));
    }
}
