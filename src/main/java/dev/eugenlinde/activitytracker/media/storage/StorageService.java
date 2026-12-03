package dev.eugenlinde.activitytracker.media.storage;

import java.io.InputStream;
import org.springframework.core.io.Resource;

public interface StorageService {

    String store(InputStream content);

    Resource load(String storageKey);

    void delete(String storageKey);
}
