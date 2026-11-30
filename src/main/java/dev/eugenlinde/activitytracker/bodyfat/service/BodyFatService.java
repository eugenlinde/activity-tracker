package dev.eugenlinde.activitytracker.bodyfat.service;

import dev.eugenlinde.activitytracker.bodyfat.BodyFatEntryRepository;
import dev.eugenlinde.activitytracker.bodyfat.dto.BodyFatResponse;
import dev.eugenlinde.activitytracker.bodyfat.model.BodyFatEntry;
import dev.eugenlinde.activitytracker.common.EntryDatePolicy;
import dev.eugenlinde.activitytracker.common.EntrySource;
import dev.eugenlinde.activitytracker.common.exception.BodyFatEntryNotFoundException;
import dev.eugenlinde.activitytracker.user.UserRepository;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.math.BigDecimal;
import java.time.LocalDate;
import java.util.List;
import java.util.Optional;

@Service
@Transactional
public class BodyFatService {
    private static final int DEFAULT_RANGE_WEEKS = 12;

    private final BodyFatEntryRepository bodyFatEntryRepository;
    private final UserRepository userRepository;
    private final EntryDatePolicy entryDatePolicy;

    public BodyFatService(
            BodyFatEntryRepository bodyFatEntryRepository,
            UserRepository userRepository,
            EntryDatePolicy entryDatePolicy
    ) {
        this.bodyFatEntryRepository = bodyFatEntryRepository;
        this.userRepository = userRepository;
        this.entryDatePolicy = entryDatePolicy;
    }

    @Transactional(readOnly = true)
    public List<BodyFatResponse> findAll(Long userId, LocalDate from, LocalDate to) {
        LocalDate rangeEnd = to != null ? to : entryDatePolicy.latestAllowedDate();
        LocalDate rangeStart = from != null ? from : entryDatePolicy.today().minusWeeks(DEFAULT_RANGE_WEEKS);
        return bodyFatEntryRepository
                .findAllByUserIdAndEntryDateBetweenOrderByEntryDateAsc(userId, rangeStart, rangeEnd)
                .stream()
                .map(BodyFatResponse::from)
                .toList();
    }

    @Transactional(readOnly = true)
    public BodyFatResponse find(Long userId, LocalDate date) {
        return bodyFatEntryRepository
                .findByUserIdAndEntryDate(userId, date)
                .map(BodyFatResponse::from)
                .orElseThrow(BodyFatEntryNotFoundException::new);
    }

    public BodyFatResponse upsert(Long userId, LocalDate date, BigDecimal bodyFatPercent) {
        entryDatePolicy.requireNotInFuture(date);
        BodyFatEntry entry = bodyFatEntryRepository
                .findByUserIdAndEntryDate(userId, date)
                .orElseGet(() -> newEntry(userId, date));
        entry.setBodyFatPercent(bodyFatPercent);
        entry.setSource(EntrySource.MANUAL);
        return BodyFatResponse.from(bodyFatEntryRepository.saveAndFlush(entry));
    }

    public boolean saveFromAppleHealth(Long userId, LocalDate date, BigDecimal bodyFatPercent) {
        Optional<BodyFatEntry> existing = bodyFatEntryRepository.findByUserIdAndEntryDate(userId, date);
        if (existing.isPresent()) {
            BodyFatEntry entry = existing.get();
            if (entry.getSource() != EntrySource.APPLE_HEALTH
                    || entry.getBodyFatPercent().compareTo(bodyFatPercent) == 0) {
                return false;
            }
            entry.setBodyFatPercent(bodyFatPercent);
            bodyFatEntryRepository.saveAndFlush(entry);
            return true;
        }
        BodyFatEntry entry = newEntry(userId, date);
        entry.setBodyFatPercent(bodyFatPercent);
        entry.setSource(EntrySource.APPLE_HEALTH);
        bodyFatEntryRepository.saveAndFlush(entry);
        return true;
    }

    public void delete(Long userId, LocalDate date) {
        BodyFatEntry entry = bodyFatEntryRepository
                .findByUserIdAndEntryDate(userId, date)
                .orElseThrow(BodyFatEntryNotFoundException::new);
        bodyFatEntryRepository.delete(entry);
    }

    private BodyFatEntry newEntry(Long userId, LocalDate date) {
        BodyFatEntry entry = new BodyFatEntry();
        entry.setUser(userRepository.getReferenceById(userId));
        entry.setEntryDate(date);
        return entry;
    }
}
