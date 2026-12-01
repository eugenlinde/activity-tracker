package dev.eugenlinde.activitytracker.weight.service;

import dev.eugenlinde.activitytracker.common.EntryDatePolicy;
import dev.eugenlinde.activitytracker.common.EntrySource;
import dev.eugenlinde.activitytracker.common.exception.WeightEntryNotFoundException;
import dev.eugenlinde.activitytracker.user.UserRepository;
import dev.eugenlinde.activitytracker.weight.WeightEntryRepository;
import dev.eugenlinde.activitytracker.weight.dto.WeightResponse;
import dev.eugenlinde.activitytracker.weight.model.WeightEntry;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.math.BigDecimal;
import java.time.LocalDate;
import java.util.List;
import java.util.Optional;

@Service
@Transactional
public class WeightService {
    private static final int DEFAULT_RANGE_WEEKS = 12;

    private final WeightEntryRepository weightEntryRepository;
    private final UserRepository userRepository;
    private final EntryDatePolicy entryDatePolicy;

    public WeightService(
            WeightEntryRepository weightEntryRepository,
            UserRepository userRepository,
            EntryDatePolicy entryDatePolicy
    ) {
        this.weightEntryRepository = weightEntryRepository;
        this.userRepository = userRepository;
        this.entryDatePolicy = entryDatePolicy;
    }

    @Transactional(readOnly = true)
    public List<WeightResponse> findAll(Long userId, LocalDate from, LocalDate to) {
        LocalDate rangeEnd = to != null ? to : entryDatePolicy.latestAllowedDate();
        LocalDate rangeStart = from != null ? from : entryDatePolicy.today().minusWeeks(DEFAULT_RANGE_WEEKS);
        return weightEntryRepository
                .findAllByUserIdAndEntryDateBetweenOrderByEntryDateAsc(userId, rangeStart, rangeEnd)
                .stream()
                .map(WeightResponse::from)
                .toList();
    }

    @Transactional(readOnly = true)
    public WeightResponse find(Long userId, LocalDate date) {
        return weightEntryRepository
                .findByUserIdAndEntryDate(userId, date)
                .map(WeightResponse::from)
                .orElseThrow(WeightEntryNotFoundException::new);
    }

    public WeightResponse upsert(Long userId, LocalDate date, BigDecimal weightKg) {
        entryDatePolicy.requireNotInFuture(date);
        WeightEntry entry = weightEntryRepository
                .findByUserIdAndEntryDate(userId, date)
                .orElseGet(() -> newEntry(userId, date));
        entry.setWeightKg(weightKg);
        entry.setSource(EntrySource.MANUAL);
        return WeightResponse.from(weightEntryRepository.saveAndFlush(entry));
    }

    public boolean saveFromAppleHealth(Long userId, LocalDate date, BigDecimal weightKg) {
        Optional<WeightEntry> existing = weightEntryRepository.findByUserIdAndEntryDate(userId, date);
        if (existing.isPresent()) {
            WeightEntry entry = existing.get();
            if (entry.getSource() != EntrySource.APPLE_HEALTH || entry.getWeightKg().compareTo(weightKg) == 0) {
                return false;
            }
            entry.setWeightKg(weightKg);
            weightEntryRepository.saveAndFlush(entry);
            return true;
        }
        WeightEntry entry = newEntry(userId, date);
        entry.setWeightKg(weightKg);
        entry.setSource(EntrySource.APPLE_HEALTH);
        weightEntryRepository.saveAndFlush(entry);
        return true;
    }

    public void delete(Long userId, LocalDate date) {
        WeightEntry entry = weightEntryRepository
                .findByUserIdAndEntryDate(userId, date)
                .orElseThrow(WeightEntryNotFoundException::new);
        weightEntryRepository.delete(entry);
    }

    private WeightEntry newEntry(Long userId, LocalDate date) {
        WeightEntry entry = new WeightEntry();
        entry.setUser(userRepository.getReferenceById(userId));
        entry.setEntryDate(date);
        return entry;
    }
}
