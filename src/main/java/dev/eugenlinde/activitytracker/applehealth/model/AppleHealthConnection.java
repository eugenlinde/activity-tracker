package dev.eugenlinde.activitytracker.applehealth.model;

import dev.eugenlinde.activitytracker.user.model.User;
import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.FetchType;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import jakarta.persistence.JoinColumn;
import jakarta.persistence.ManyToOne;
import jakarta.persistence.Table;
import lombok.Getter;
import lombok.Setter;

import java.time.Instant;

@Entity
@Table(name = "apple_health_connections")
public class AppleHealthConnection {
    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    @Getter
    private Long id;

    @ManyToOne(fetch = FetchType.LAZY)
    @JoinColumn(name = "user_id", nullable = false)
    @Getter
    @Setter
    private User user;

    @Column(name = "token_hash", nullable = false, length = 64)
    @Getter
    @Setter
    private String tokenHash;

    @Column(name = "token_created_at", nullable = false)
    @Getter
    @Setter
    private Instant tokenCreatedAt;

    @Column(name = "last_sync_at")
    @Getter
    @Setter
    private Instant lastSyncAt;

    @Column(name = "last_weights_saved")
    @Getter
    @Setter
    private Integer lastWeightsSaved;

    @Column(name = "last_weights_unchanged")
    @Getter
    @Setter
    private Integer lastWeightsUnchanged;

    @Column(name = "last_weights_skipped")
    @Getter
    @Setter
    private Integer lastWeightsSkipped;

    @Column(name = "last_body_fat_saved")
    @Getter
    @Setter
    private Integer lastBodyFatSaved;

    @Column(name = "last_body_fat_unchanged")
    @Getter
    @Setter
    private Integer lastBodyFatUnchanged;

    @Column(name = "last_body_fat_skipped")
    @Getter
    @Setter
    private Integer lastBodyFatSkipped;
}
