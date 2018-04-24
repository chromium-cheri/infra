'use strict';

/**
 * `<mr-image-carousel>` ....
 *
 * This creates a carousel of images to browser through.
 *
 */
class MrImageCarousel extends Polymer.Element {
  static get is() {
    return 'mr-image-carousel';
  }

  static get properties() {
    return {
      focusedIndex: {
        type: Number,
        value: 0,
      },
      images: {
        type: Array,
        value: [
          '/elements/mock-data/screenshot1.png',
          '/elements/mock-data/screenshot2.png',
          '/elements/mock-data/screenshot3.png',
          '/elements/mock-data/screenshot4.png',
          '/elements/mock-data/screenshot5.png',
        ],
        observer: '_preloadImages',
      },
      _focusedImage: {
        type: String,
        computed: '_computeFocusedImage(images, focusedIndex)',
      },
      _showNav: {
        type: Boolean,
        computed: '_computeShowNav(images.length)',
      },
      _prevImage: {
        type: String,
        computed: '_computePrevImage(images, focusedIndex)',
      },
      _nextImage: {
        type: String,
        computed: '_computeNextImage(images, focusedIndex)',
      },
    };
  }

  _computeFocusedClass(focusedIndex, i) {
    if (focusedIndex === i) {
      return 'focused';
    }
    return '';
  }

  _computeFocusedImage(images, i) {
    if (!images || i >= images.length || i < 0) return;
    return images[i];
  }

  _computeNextImage(images, i) {
    if (!images || i >= images.length || i < 0) return;
    return images[(i + 1) % images.length];
  }

  _computePrevImage(images, i) {
    if (!images || i >= images.length || i < 0) return;
    return images[(i - 1 + images.length) % images.length];
  }

  _computeShowNav(len) {
    return len > 1;
  }

  _focusNextImage() {
    this.focusedIndex = (this.focusedIndex + 1) % this.images.length;
  }

  _focusPrevImage() {
    const l = this.images.length;
    this.focusedIndex = (this.focusedIndex - 1 + l) % l;
  }

  _handleNavClick(evt) {
    this.focusedIndex = evt.target.dataset.index * 1;
  }

  _preloadImages(images) {
    images.forEach((img) => {
      let image = new Image();
      image.src = img;
    });
  }

  _showImage() {
    this.$.showImage.open();
  }
}
customElements.define(MrImageCarousel.is, MrImageCarousel);
