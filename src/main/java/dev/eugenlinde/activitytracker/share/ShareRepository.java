package dev.eugenlinde.activitytracker.share;

import dev.eugenlinde.activitytracker.share.model.Share;
import org.springframework.data.jpa.repository.EntityGraph;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;

import java.util.List;
import java.util.Optional;

public interface ShareRepository extends JpaRepository<Share, Long> {
    @EntityGraph(attributePaths = "viewer")
    List<Share> findAllByOwnerId(Long ownerId);

    @EntityGraph(attributePaths = "owner")
    List<Share> findAllByViewerId(Long viewerId);

    Optional<Share> findByIdAndOwnerId(Long id, Long ownerId);

    boolean existsByOwnerIdAndViewerId(Long ownerId, Long viewerId);

    boolean existsByViewerId(Long viewerId);

    void deleteAllByOwnerIdOrViewerId(Long ownerId, Long viewerId);

    @Modifying(flushAutomatically = true, clearAutomatically = true)
    @Query(value = "delete from shares where viewer_id = :viewerId", nativeQuery = true)
    void deleteAllRowsByViewerId(@Param("viewerId") Long viewerId);
}
