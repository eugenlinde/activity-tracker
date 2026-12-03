package dev.eugenlinde.activitytracker.share.service;

import dev.eugenlinde.activitytracker.common.exception.SelfShareException;
import dev.eugenlinde.activitytracker.common.exception.ShareExistsException;
import dev.eugenlinde.activitytracker.common.exception.ShareNotFoundException;
import dev.eugenlinde.activitytracker.common.exception.ViewerNotAllowedException;
import dev.eugenlinde.activitytracker.demo.service.DemoDataService;
import dev.eugenlinde.activitytracker.share.ShareRepository;
import dev.eugenlinde.activitytracker.share.dto.ShareCreatedResponse;
import dev.eugenlinde.activitytracker.share.dto.ShareResponse;
import dev.eugenlinde.activitytracker.share.model.Share;
import dev.eugenlinde.activitytracker.user.EmailAddress;
import dev.eugenlinde.activitytracker.user.UserRepository;
import dev.eugenlinde.activitytracker.user.model.Role;
import dev.eugenlinde.activitytracker.user.model.User;
import dev.eugenlinde.activitytracker.user.service.ViewerAccountService;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.util.List;
import java.util.Optional;

@Service
@Transactional
public class ShareService {
    private final ShareRepository shareRepository;
    private final UserRepository userRepository;
    private final ViewerAccountService viewerAccountService;

    public ShareService(
            ShareRepository shareRepository,
            UserRepository userRepository,
            ViewerAccountService viewerAccountService
    ) {
        this.shareRepository = shareRepository;
        this.userRepository = userRepository;
        this.viewerAccountService = viewerAccountService;
    }

    public ShareCreatedResponse create(Long ownerId, String rawViewerEmail, String name) {
        String viewerEmail = EmailAddress.normalize(rawViewerEmail);
        Optional<User> existing = userRepository.findFirstByEmailIgnoreCaseOrderByIdAsc(viewerEmail);
        if (existing.isPresent() && existing.get().getId().equals(ownerId)) {
            throw new SelfShareException();
        }
        if (DemoDataService.DEMO_EMAIL.equals(viewerEmail)) {
            throw new ViewerNotAllowedException();
        }

        User viewer;
        String password = null;
        if (existing.isPresent()) {
            viewer = existing.get();
            if (viewer.getRole() != Role.VIEWER) {
                throw new ViewerNotAllowedException();
            }
            if (shareRepository.existsByOwnerIdAndViewerId(ownerId, viewer.getId())) {
                throw new ShareExistsException();
            }
        } else {
            ViewerAccountService.CreatedViewer created = viewerAccountService.createViewer(viewerEmail, name);
            viewer = created.user();
            password = created.password();
        }

        Share share = new Share();
        share.setOwner(userRepository.getReferenceById(ownerId));
        share.setViewer(viewer);
        Share saved = shareRepository.save(share);

        return new ShareCreatedResponse(saved.getId(), viewer.getEmail(), displayName(viewer), password);
    }

    @Transactional(readOnly = true)
    public List<ShareResponse> getUserShares(Long ownerId) {
        List<Share> userShares = shareRepository.findAllByOwnerId(ownerId);

        return userShares
                .stream()
                .map(share -> new ShareResponse(
                        share.getId(),
                        share.getOwner().getId(),
                        share.getViewer().getEmail(),
                        displayName(share.getViewer())
                ))
                .toList();
    }

    @Transactional(readOnly = true)
    public List<ShareResponse> getUserReceivedShares(Long viewerId) {
        List<Share> userShares = shareRepository.findAllByViewerId(viewerId);

        return userShares
                .stream()
                .map(share -> new ShareResponse(
                        share.getId(),
                        share.getOwner().getId(),
                        share.getOwner().getEmail(),
                        null
                ))
                .toList();
    }

    public void deleteById(Long id, Long ownerId) {
        Share share = shareRepository.findByIdAndOwnerId(id, ownerId).orElseThrow(ShareNotFoundException::new);
        User viewer = share.getViewer();
        shareRepository.delete(share);
        shareRepository.flush();
        if (viewer.getRole() == Role.VIEWER && !shareRepository.existsByViewerId(viewer.getId())) {
            Long viewerId = viewer.getId();
            shareRepository.deleteAllRowsByViewerId(viewerId);
            viewerAccountService.deleteViewer(viewerId);
        }
    }

    private String displayName(User user) {
        String firstName = user.getFirstName();
        return firstName == null || firstName.isBlank() ? null : firstName;
    }
}
