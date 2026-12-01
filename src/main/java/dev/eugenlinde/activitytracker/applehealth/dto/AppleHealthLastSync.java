package dev.eugenlinde.activitytracker.applehealth.dto;

import java.time.Instant;

public record AppleHealthLastSync(Instant at, SyncCounts weights, SyncCounts bodyFat) {
}
