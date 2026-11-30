package dev.eugenlinde.activitytracker.applehealth.service;

import dev.eugenlinde.activitytracker.applehealth.dto.AppleHealthSyncResponse;
import dev.eugenlinde.activitytracker.applehealth.dto.SyncCounts;
import dev.eugenlinde.activitytracker.bodyfat.service.BodyFatService;
import dev.eugenlinde.activitytracker.common.EntryDatePolicy;
import dev.eugenlinde.activitytracker.common.exception.InvalidSyncBodyException;
import dev.eugenlinde.activitytracker.weight.service.WeightService;
import lombok.extern.slf4j.Slf4j;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import tools.jackson.core.JacksonException;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.ObjectMapper;

import java.math.BigDecimal;
import java.time.Clock;
import java.time.Instant;
import java.time.LocalDate;
import java.util.Map;
import java.util.TreeMap;
import java.util.function.UnaryOperator;

@Slf4j
@Service
@Transactional
public class AppleHealthSyncService {
    private static final int MAX_ENTRIES = 1000;

    private final AppleHealthTokenService tokenService;
    private final WeightService weightService;
    private final BodyFatService bodyFatService;
    private final EntryDatePolicy entryDatePolicy;
    private final ObjectMapper objectMapper;
    private final Clock clock;

    public AppleHealthSyncService(
            AppleHealthTokenService tokenService,
            WeightService weightService,
            BodyFatService bodyFatService,
            EntryDatePolicy entryDatePolicy,
            ObjectMapper objectMapper,
            Clock clock
    ) {
        this.tokenService = tokenService;
        this.weightService = weightService;
        this.bodyFatService = bodyFatService;
        this.entryDatePolicy = entryDatePolicy;
        this.objectMapper = objectMapper;
        this.clock = clock;
    }

    public AppleHealthSyncResponse sync(String authorizationHeader, String body) {
        Long userId = tokenService.requireUserId(authorizationHeader);
        JsonNode root = readBody(body);
        JsonNode weights = readList(root, "weights");
        JsonNode bodyFat = readList(root, "bodyFat");
        if (weights.size() + bodyFat.size() > MAX_ENTRIES) {
            throw InvalidSyncBodyException.tooManyEntries();
        }
        LocalDate latestAllowed = entryDatePolicy.latestAllowedDate();
        SyncCounts weightCounts = apply(
                userId, weights, SyncSamples.WEIGHT, latestAllowed, weightService::saveFromAppleHealth);
        SyncCounts bodyFatCounts = apply(
                userId, bodyFat, SyncSamples.BODY_FAT, latestAllowed, bodyFatService::saveFromAppleHealth);
        tokenService.recordSync(userId, Instant.now(clock), weightCounts, bodyFatCounts);
        log.info("Apple Health sync for user {}: weights {}, body fat {}", userId, weightCounts, bodyFatCounts);
        return new AppleHealthSyncResponse(weightCounts, bodyFatCounts);
    }

    private JsonNode readBody(String body) {
        if (body == null || body.isBlank()) {
            throw InvalidSyncBodyException.notReadable();
        }
        JsonNode root;
        try {
            root = objectMapper.readTree(body);
        } catch (JacksonException unreadable) {
            throw InvalidSyncBodyException.notReadable();
        }
        if (root == null || !root.isObject()) {
            throw InvalidSyncBodyException.notReadable();
        }
        return root;
    }

    private JsonNode readList(JsonNode root, String field) {
        JsonNode list = root.path(field);
        if (list.isMissingNode() || list.isNull()) {
            return objectMapper.createArrayNode();
        }
        if (!list.isArray()) {
            throw InvalidSyncBodyException.notReadable();
        }
        return list;
    }

    private SyncCounts apply(
            Long userId,
            JsonNode entries,
            UnaryOperator<BigDecimal> normalise,
            LocalDate latestAllowed,
            Saver saver
    ) {
        int skipped = 0;
        Map<LocalDate, SyncSamples.Sample> latestPerDay = new TreeMap<>();
        for (int index = 0; index < entries.size(); index++) {
            SyncSamples.Sample sample = SyncSamples.read(entries.get(index), normalise);
            if (sample == null || sample.day().isAfter(latestAllowed)) {
                skipped++;
                continue;
            }
            latestPerDay.merge(
                    sample.day(),
                    sample,
                    (earlier, later) -> later.time().compareTo(earlier.time()) >= 0 ? later : earlier);
        }
        int saved = 0;
        int unchanged = 0;
        for (SyncSamples.Sample sample : latestPerDay.values()) {
            if (saver.save(userId, sample.day(), sample.value())) {
                saved++;
            } else {
                unchanged++;
            }
        }
        return new SyncCounts(saved, unchanged, skipped);
    }

    private interface Saver {
        boolean save(Long userId, LocalDate day, BigDecimal value);
    }
}
