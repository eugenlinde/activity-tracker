package dev.eugenlinde.activitytracker.applehealth.dto;

import dev.eugenlinde.activitytracker.applehealth.model.AppleHealthConnection;

import java.time.Instant;

public record AppleHealthStatusResponse(
        boolean tokenExists,
        Instant tokenCreatedAt,
        AppleHealthLastSync lastSync
) {
    public static AppleHealthStatusResponse from(AppleHealthConnection connection) {
        AppleHealthLastSync lastSync = connection.getLastSyncAt() == null
                ? null
                : new AppleHealthLastSync(
                        connection.getLastSyncAt(),
                        new SyncCounts(
                                count(connection.getLastWeightsSaved()),
                                count(connection.getLastWeightsUnchanged()),
                                count(connection.getLastWeightsSkipped())),
                        new SyncCounts(
                                count(connection.getLastBodyFatSaved()),
                                count(connection.getLastBodyFatUnchanged()),
                                count(connection.getLastBodyFatSkipped())));
        return new AppleHealthStatusResponse(true, connection.getTokenCreatedAt(), lastSync);
    }

    public static AppleHealthStatusResponse noToken() {
        return new AppleHealthStatusResponse(false, null, null);
    }

    private static int count(Integer value) {
        return value == null ? 0 : value;
    }
}
