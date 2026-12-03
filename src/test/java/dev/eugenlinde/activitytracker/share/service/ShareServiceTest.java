package dev.eugenlinde.activitytracker.share.service;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.*;

import dev.eugenlinde.activitytracker.common.exception.SelfShareException;
import dev.eugenlinde.activitytracker.common.exception.ShareExistsException;
import dev.eugenlinde.activitytracker.common.exception.ShareNotFoundException;
import dev.eugenlinde.activitytracker.common.exception.ViewerNotAllowedException;
import dev.eugenlinde.activitytracker.demo.service.DemoDataService;
import dev.eugenlinde.activitytracker.share.ShareRepository;
import dev.eugenlinde.activitytracker.share.dto.ShareCreatedResponse;
import dev.eugenlinde.activitytracker.share.dto.ShareResponse;
import dev.eugenlinde.activitytracker.share.model.Share;
import dev.eugenlinde.activitytracker.user.UserRepository;
import dev.eugenlinde.activitytracker.user.model.Role;
import dev.eugenlinde.activitytracker.user.model.User;
import dev.eugenlinde.activitytracker.user.service.ViewerAccountService;
import java.util.List;
import java.util.Optional;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.mockito.ArgumentCaptor;
import org.springframework.test.util.ReflectionTestUtils;

class ShareServiceTest {
    private final Long ownerId = 1L;
    private final Long viewerId = 2L;
    private final Long shareId = 10L;
    private final String viewerEmail = "viewer@example.com";
    private final String ownerEmail = "owner@example.com";

    private final ShareRepository mockedShareRepository = mock(ShareRepository.class);
    private final UserRepository mockedUserRepository = mock(UserRepository.class);
    private final ViewerAccountService mockedViewerAccountService = mock(ViewerAccountService.class);
    private ShareService shareService;
    private User owner;
    private User viewer;
    private Share share;

    @BeforeEach
    void setUp() {
        shareService = new ShareService(mockedShareRepository, mockedUserRepository, mockedViewerAccountService);
        owner = user(ownerId, ownerEmail, Role.USER);
        viewer = user(viewerId, viewerEmail, Role.VIEWER);
        share = new Share();
        ReflectionTestUtils.setField(share, "id", shareId);
        share.setOwner(owner);
        share.setViewer(viewer);
        when(mockedUserRepository.getReferenceById(ownerId)).thenReturn(owner);
        when(mockedShareRepository.save(any(Share.class))).thenReturn(share);
    }

    @Test
    void create_whenAddressUnknown_createsViewerSavesShareAndReturnsPassword() {
        when(mockedUserRepository.findFirstByEmailIgnoreCaseOrderByIdAsc(viewerEmail))
                .thenReturn(Optional.empty());
        viewer.setFirstName("Coach Mari");
        when(mockedViewerAccountService.createViewer(viewerEmail, "Coach Mari"))
                .thenReturn(new ViewerAccountService.CreatedViewer(viewer, "secret-password"));
        ArgumentCaptor<Share> captor = ArgumentCaptor.forClass(Share.class);

        ShareCreatedResponse response = shareService.create(ownerId, viewerEmail, "Coach Mari");

        verify(mockedShareRepository).save(captor.capture());
        assertSame(owner, captor.getValue().getOwner());
        assertSame(viewer, captor.getValue().getViewer());
        assertEquals(new ShareCreatedResponse(shareId, viewerEmail, "Coach Mari", "secret-password"), response);
    }

    @Test
    void create_whenAddressUnknownAndNoName_returnsNullName() {
        when(mockedUserRepository.findFirstByEmailIgnoreCaseOrderByIdAsc(viewerEmail))
                .thenReturn(Optional.empty());
        viewer.setFirstName("");
        when(mockedViewerAccountService.createViewer(viewerEmail, null))
                .thenReturn(new ViewerAccountService.CreatedViewer(viewer, "pw"));

        ShareCreatedResponse response = shareService.create(ownerId, viewerEmail, null);

        assertNull(response.name());
        assertEquals("pw", response.password());
    }

    @Test
    void create_whenViewerExists_savesShareWithoutCreatingAccountOrPassword() {
        when(mockedUserRepository.findFirstByEmailIgnoreCaseOrderByIdAsc(viewerEmail))
                .thenReturn(Optional.of(viewer));
        viewer.setFirstName("Stored");

        ShareCreatedResponse response = shareService.create(ownerId, viewerEmail, "Ignored");

        verifyNoInteractions(mockedViewerAccountService);
        verify(mockedShareRepository).save(any(Share.class));
        assertEquals(new ShareCreatedResponse(shareId, viewerEmail, "Stored", null), response);
    }

    @Test
    void create_whenAddressIsOwner_throwsSelfShareAndSavesNothing() {
        when(mockedUserRepository.findFirstByEmailIgnoreCaseOrderByIdAsc(ownerEmail))
                .thenReturn(Optional.of(owner));

        assertThrows(SelfShareException.class, () -> shareService.create(ownerId, ownerEmail, null));
        verify(mockedShareRepository, never()).save(any());
        verifyNoInteractions(mockedViewerAccountService);
    }

    @Test
    void create_whenDemoAddressAndNoDemoUser_throwsViewerNotAllowed() {
        when(mockedUserRepository.findFirstByEmailIgnoreCaseOrderByIdAsc(DemoDataService.DEMO_EMAIL))
                .thenReturn(Optional.empty());

        assertThrows(
                ViewerNotAllowedException.class, () -> shareService.create(ownerId, DemoDataService.DEMO_EMAIL, null));
        verify(mockedShareRepository, never()).save(any());
        verifyNoInteractions(mockedViewerAccountService);
    }

    @Test
    void create_whenDemoAddressAndDemoUserExists_throwsViewerNotAllowed() {
        User demo = user(99L, DemoDataService.DEMO_EMAIL, Role.DEMO);
        when(mockedUserRepository.findFirstByEmailIgnoreCaseOrderByIdAsc(DemoDataService.DEMO_EMAIL))
                .thenReturn(Optional.of(demo));

        assertThrows(
                ViewerNotAllowedException.class, () -> shareService.create(ownerId, DemoDataService.DEMO_EMAIL, null));
        verify(mockedShareRepository, never()).save(any());
    }

    @Test
    void create_whenAddressBelongsToUser_throwsViewerNotAllowedAndSavesNothing() {
        User other = user(5L, "other@example.com", Role.USER);
        when(mockedUserRepository.findFirstByEmailIgnoreCaseOrderByIdAsc("other@example.com"))
                .thenReturn(Optional.of(other));

        assertThrows(ViewerNotAllowedException.class, () -> shareService.create(ownerId, "other@example.com", null));
        verify(mockedShareRepository, never()).save(any());
        verifyNoInteractions(mockedViewerAccountService);
    }

    @Test
    void create_whenShareAlreadyActive_throwsShareExistsAndSavesNothing() {
        when(mockedUserRepository.findFirstByEmailIgnoreCaseOrderByIdAsc(viewerEmail))
                .thenReturn(Optional.of(viewer));
        when(mockedShareRepository.existsByOwnerIdAndViewerId(ownerId, viewerId))
                .thenReturn(true);

        assertThrows(ShareExistsException.class, () -> shareService.create(ownerId, viewerEmail, null));
        verify(mockedShareRepository, never()).save(any());
    }

    @Test
    void create_whenAddressHasCapitalsAndSpaces_createsViewerWithNormalisedAddress() {
        when(mockedUserRepository.findFirstByEmailIgnoreCaseOrderByIdAsc(viewerEmail))
                .thenReturn(Optional.empty());
        when(mockedViewerAccountService.createViewer(viewerEmail, null))
                .thenReturn(new ViewerAccountService.CreatedViewer(viewer, "pw"));

        shareService.create(ownerId, "  Viewer@Example.COM ", null);

        verify(mockedViewerAccountService).createViewer("viewer@example.com", null);
        verify(mockedShareRepository).save(any(Share.class));
    }

    @Test
    void create_whenExistingViewerTypedWithOtherCapitals_savesShareWithoutTouchingAccounts() {
        when(mockedUserRepository.findFirstByEmailIgnoreCaseOrderByIdAsc(viewerEmail))
                .thenReturn(Optional.of(viewer));

        shareService.create(ownerId, "VIEWER@example.com", null);

        verifyNoInteractions(mockedViewerAccountService);
        verify(mockedShareRepository).save(any(Share.class));
    }

    @Test
    void create_whenOwnerAddressTypedWithOtherCapitals_throwsSelfShare() {
        when(mockedUserRepository.findFirstByEmailIgnoreCaseOrderByIdAsc(ownerEmail))
                .thenReturn(Optional.of(owner));

        assertThrows(SelfShareException.class, () -> shareService.create(ownerId, "Owner@Example.com", null));
        verify(mockedShareRepository, never()).save(any());
    }

    @Test
    void create_whenDemoAddressTypedWithOtherCapitals_throwsViewerNotAllowed() {
        assertThrows(ViewerNotAllowedException.class, () -> shareService.create(ownerId, "Demo@Demo.invalid", null));
        verify(mockedShareRepository, never()).save(any());
        verifyNoInteractions(mockedViewerAccountService);
    }

    @Test
    void create_whenSharedViewerTypedWithOtherCapitals_throwsShareExists() {
        when(mockedUserRepository.findFirstByEmailIgnoreCaseOrderByIdAsc(viewerEmail))
                .thenReturn(Optional.of(viewer));
        when(mockedShareRepository.existsByOwnerIdAndViewerId(ownerId, viewerId))
                .thenReturn(true);

        assertThrows(ShareExistsException.class, () -> shareService.create(ownerId, "ViEwEr@example.com", null));
        verify(mockedShareRepository, never()).save(any());
    }

    @Test
    void getUserShares_mapsViewerEmailAndName() {
        viewer.setFirstName("Coach Mari");
        when(mockedShareRepository.findAllByOwnerId(ownerId)).thenReturn(List.of(share));

        assertEquals(
                List.of(new ShareResponse(shareId, ownerId, viewerEmail, "Coach Mari")),
                shareService.getUserShares(ownerId));
    }

    @Test
    void getUserShares_whenNameBlank_mapsNull() {
        viewer.setFirstName("  ");
        when(mockedShareRepository.findAllByOwnerId(ownerId)).thenReturn(List.of(share));

        assertEquals(
                List.of(new ShareResponse(shareId, ownerId, viewerEmail, null)), shareService.getUserShares(ownerId));
    }

    @Test
    void getUserReceivedShares_mapsOwnerEmailWithNullName() {
        owner.setFirstName("Owner Name");
        when(mockedShareRepository.findAllByViewerId(viewerId)).thenReturn(List.of(share));

        assertEquals(
                List.of(new ShareResponse(shareId, ownerId, ownerEmail, null)),
                shareService.getUserReceivedShares(viewerId));
    }

    @Test
    void deleteById_whenLastShareOfViewer_removesRowsAndDeletesViewer() {
        when(mockedShareRepository.findByIdAndOwnerId(shareId, ownerId)).thenReturn(Optional.of(share));
        when(mockedShareRepository.existsByViewerId(viewerId)).thenReturn(false);

        shareService.deleteById(shareId, ownerId);

        verify(mockedShareRepository).delete(share);
        verify(mockedShareRepository).deleteAllRowsByViewerId(viewerId);
        verify(mockedViewerAccountService).deleteViewer(viewerId);
    }

    @Test
    void deleteById_whenViewerHasAnotherShare_keepsViewer() {
        when(mockedShareRepository.findByIdAndOwnerId(shareId, ownerId)).thenReturn(Optional.of(share));
        when(mockedShareRepository.existsByViewerId(viewerId)).thenReturn(true);

        shareService.deleteById(shareId, ownerId);

        verify(mockedShareRepository).delete(share);
        verify(mockedShareRepository, never()).deleteAllRowsByViewerId(any());
        verify(mockedViewerAccountService, never()).deleteViewer(any());
    }

    @Test
    void deleteById_whenViewerIsFullAccount_neverDeletesIt() {
        viewer.setRole(Role.USER);
        when(mockedShareRepository.findByIdAndOwnerId(shareId, ownerId)).thenReturn(Optional.of(share));
        when(mockedShareRepository.existsByViewerId(viewerId)).thenReturn(false);

        shareService.deleteById(shareId, ownerId);

        verify(mockedShareRepository).delete(share);
        verify(mockedShareRepository, never()).deleteAllRowsByViewerId(any());
        verify(mockedViewerAccountService, never()).deleteViewer(any());
    }

    @Test
    void deleteById_whenNotOwned_throwsShareNotFoundAndDeletesNothing() {
        when(mockedShareRepository.findByIdAndOwnerId(shareId, viewerId)).thenReturn(Optional.empty());

        assertThrows(ShareNotFoundException.class, () -> shareService.deleteById(shareId, viewerId));
        verify(mockedShareRepository, never()).delete(any());
        verifyNoInteractions(mockedViewerAccountService);
    }

    private User user(Long id, String email, Role role) {
        User user = new User();
        ReflectionTestUtils.setField(user, "id", id);
        user.setEmail(email);
        user.setFirstName("");
        user.setRole(role);
        return user;
    }
}
