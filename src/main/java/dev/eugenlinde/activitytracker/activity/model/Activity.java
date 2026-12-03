package dev.eugenlinde.activitytracker.activity.model;

import dev.eugenlinde.activitytracker.user.model.User;
import jakarta.persistence.*;
import java.time.Duration;
import java.time.Instant;
import lombok.Getter;
import lombok.Setter;
import org.hibernate.annotations.CreationTimestamp;
import org.hibernate.annotations.JdbcTypeCode;
import org.hibernate.annotations.UpdateTimestamp;
import org.hibernate.type.SqlTypes;

@Entity
@Table(name = "activities")
public class Activity {
    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    @Getter
    private Long id;

    @Column(nullable = false)
    @Enumerated(EnumType.STRING)
    @Getter
    @Setter
    private ActivityType activityType;

    @Column()
    @Getter
    @Setter
    private Duration duration;

    @JdbcTypeCode(SqlTypes.JSON)
    @Column(columnDefinition = "jsonb")
    @Getter
    @Setter
    private Session details;

    @Column()
    @Getter
    @Setter
    private String notes;

    @Column(length = 64)
    @Getter
    @Setter
    private String importFingerprint;

    @Column()
    @Getter
    @Setter
    private Instant startedAt;

    @CreationTimestamp
    @Getter
    private Instant createdAt;

    @UpdateTimestamp
    @Getter
    private Instant updatedAt;

    @ManyToOne(fetch = FetchType.LAZY)
    @JoinColumn(name = "user_id", nullable = false)
    @Getter
    @Setter
    private User user;
}
