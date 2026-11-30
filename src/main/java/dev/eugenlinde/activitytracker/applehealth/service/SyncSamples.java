package dev.eugenlinde.activitytracker.applehealth.service;

import tools.jackson.databind.JsonNode;

import java.math.BigDecimal;
import java.math.RoundingMode;
import java.time.LocalDate;
import java.time.LocalDateTime;
import java.time.LocalTime;
import java.time.OffsetDateTime;
import java.time.format.DateTimeParseException;
import java.util.function.UnaryOperator;
import java.util.regex.Pattern;

final class SyncSamples {
    private static final Pattern PLAIN_DECIMAL = Pattern.compile("[+-]?\\d+(?:[.,]\\d+)?");
    private static final int DATE_LENGTH = 10;
    private static final BigDecimal HUNDRED = BigDecimal.valueOf(100);
    private static final BigDecimal WEIGHT_MIN = new BigDecimal("20.0");
    private static final BigDecimal WEIGHT_MAX = new BigDecimal("400.0");
    private static final BigDecimal BODY_FAT_MIN = new BigDecimal("3.0");
    private static final BigDecimal BODY_FAT_MAX = new BigDecimal("60.0");

    static final UnaryOperator<BigDecimal> WEIGHT = value -> inRange(round(value), WEIGHT_MIN, WEIGHT_MAX);
    static final UnaryOperator<BigDecimal> BODY_FAT = value -> inRange(
            round(value.compareTo(BigDecimal.ONE) < 0 ? value.multiply(HUNDRED) : value),
            BODY_FAT_MIN,
            BODY_FAT_MAX);

    record Sample(LocalDate day, LocalTime time, BigDecimal value) {
    }

    private SyncSamples() {
    }

    static Sample read(JsonNode entry, UnaryOperator<BigDecimal> normalise) {
        if (entry == null || !entry.isObject()) {
            return null;
        }
        JsonNode dateNode = entry.path("date");
        if (!dateNode.isString()) {
            return null;
        }
        LocalDateTime moment = readMoment(dateNode.asString());
        if (moment == null) {
            return null;
        }
        BigDecimal raw = readNumber(entry.path("value"));
        if (raw == null) {
            return null;
        }
        BigDecimal value = normalise.apply(raw);
        if (value == null) {
            return null;
        }
        return new Sample(moment.toLocalDate(), moment.toLocalTime(), value);
    }

    private static LocalDateTime readMoment(String text) {
        if (text.length() < DATE_LENGTH) {
            return null;
        }
        try {
            if (text.length() == DATE_LENGTH) {
                return LocalDate.parse(text).atTime(LocalTime.MIDNIGHT);
            }
            try {
                return OffsetDateTime.parse(text).toLocalDateTime();
            } catch (DateTimeParseException notOffset) {
                return LocalDateTime.parse(text);
            }
        } catch (DateTimeParseException notADate) {
            return null;
        }
    }

    private static BigDecimal readNumber(JsonNode node) {
        try {
            if (node.isNumber()) {
                return node.decimalValue();
            }
            if (node.isString()) {
                String text = node.asString();
                if (PLAIN_DECIMAL.matcher(text).matches()) {
                    return new BigDecimal(text.replace(',', '.'));
                }
            }
        } catch (RuntimeException unreadable) {
            return null;
        }
        return null;
    }

    private static BigDecimal round(BigDecimal value) {
        return value.setScale(1, RoundingMode.HALF_UP);
    }

    private static BigDecimal inRange(BigDecimal value, BigDecimal min, BigDecimal max) {
        return value.compareTo(min) < 0 || value.compareTo(max) > 0 ? null : value;
    }
}
