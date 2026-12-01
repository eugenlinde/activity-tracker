package dev.eugenlinde.activitytracker.applehealth.service;

import dev.eugenlinde.activitytracker.applehealth.AppleHealthConnectionRepository;
import dev.eugenlinde.activitytracker.applehealth.dto.AppleHealthStatusResponse;
import dev.eugenlinde.activitytracker.applehealth.dto.AppleHealthTokenResponse;
import dev.eugenlinde.activitytracker.applehealth.dto.SyncCounts;
import dev.eugenlinde.activitytracker.applehealth.model.AppleHealthConnection;
import dev.eugenlinde.activitytracker.common.exception.InvalidSyncTokenException;
import dev.eugenlinde.activitytracker.common.exception.SyncTokenNotFoundException;
import dev.eugenlinde.activitytracker.user.UserRepository;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.security.SecureRandom;
import java.time.Clock;
import java.time.Instant;
import java.util.Base64;
import java.util.HexFormat;

@Service
@Transactional
public class AppleHealthTokenService {
    private static final int TOKEN_BYTES = 32;
    private static final String SCHEME_PREFIX = "Bearer ";

    private final AppleHealthConnectionRepository connectionRepository;
    private final UserRepository userRepository;
    private final Clock clock;
    private final SecureRandom secureRandom = new SecureRandom();

    public AppleHealthTokenService(
            AppleHealthConnectionRepository connectionRepository,
            UserRepository userRepository,
            Clock clock
    ) {
        this.connectionRepository = connectionRepository;
        this.userRepository = userRepository;
        this.clock = clock;
    }

    @Transactional(readOnly = true)
    public AppleHealthStatusResponse status(Long userId) {
        return connectionRepository
                .findByUserId(userId)
                .map(AppleHealthStatusResponse::from)
                .orElseGet(AppleHealthStatusResponse::noToken);
    }

    public AppleHealthTokenResponse createOrReplace(Long userId) {
        byte[] bytes = new byte[TOKEN_BYTES];
        secureRandom.nextBytes(bytes);
        String token = Base64.getUrlEncoder().withoutPadding().encodeToString(bytes);
        AppleHealthConnection connection = connectionRepository
                .findByUserId(userId)
                .orElseGet(() -> newConnection(userId));
        connection.setTokenHash(hash(token));
        connection.setTokenCreatedAt(Instant.now(clock));
        AppleHealthConnection saved = connectionRepository.saveAndFlush(connection);
        return new AppleHealthTokenResponse(token, AppleHealthStatusResponse.from(saved));
    }

    public void remove(Long userId) {
        AppleHealthConnection connection = connectionRepository
                .findByUserId(userId)
                .orElseThrow(SyncTokenNotFoundException::new);
        connectionRepository.delete(connection);
    }

    public Long requireUserId(String authorizationHeader) {
        if (authorizationHeader == null
                || !authorizationHeader.regionMatches(true, 0, SCHEME_PREFIX, 0, SCHEME_PREFIX.length())) {
            throw new InvalidSyncTokenException();
        }
        String token = authorizationHeader.substring(SCHEME_PREFIX.length());
        if (token.isBlank()) {
            throw new InvalidSyncTokenException();
        }
        return connectionRepository
                .findByTokenHash(hash(token))
                .map(connection -> connection.getUser().getId())
                .orElseThrow(InvalidSyncTokenException::new);
    }

    public void recordSync(Long userId, Instant at, SyncCounts weights, SyncCounts bodyFat) {
        connectionRepository.findByUserId(userId).ifPresent(connection -> {
            connection.setLastSyncAt(at);
            connection.setLastWeightsSaved(weights.saved());
            connection.setLastWeightsUnchanged(weights.unchanged());
            connection.setLastWeightsSkipped(weights.skipped());
            connection.setLastBodyFatSaved(bodyFat.saved());
            connection.setLastBodyFatUnchanged(bodyFat.unchanged());
            connection.setLastBodyFatSkipped(bodyFat.skipped());
            connectionRepository.save(connection);
        });
    }

    private AppleHealthConnection newConnection(Long userId) {
        AppleHealthConnection connection = new AppleHealthConnection();
        connection.setUser(userRepository.getReferenceById(userId));
        return connection;
    }

    private static String hash(String token) {
        try {
            byte[] digest = MessageDigest.getInstance("SHA-256").digest(token.getBytes(StandardCharsets.UTF_8));
            return HexFormat.of().formatHex(digest);
        } catch (NoSuchAlgorithmException impossible) {
            throw new IllegalStateException("SHA-256 is not available");
        }
    }
}
