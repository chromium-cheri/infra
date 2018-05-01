'use strict';

/**
 * `<mr-image-carousel>`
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
      images: {
        type: Array,
        value: [
          '/elements/mock-data/screenshot1.png',
          '/elements/mock-data/screenshot2.png',
          '/elements/mock-data/screenshot3.png',
          '/elements/mock-data/screenshot4.png',
          '/elements/mock-data/screenshot5.png',
        ],
      },
      _shownImage: {
        type: String,
        value: '',
        computed: '_computeShownImage(images, _shownIndex)',
      },
      _shownIndex: {
        type: Number,
        value: 0,
      },
    };
  }

  _computeShownImage(images, i) {
    return images[i];
  }

  _showImage(evt) {
    this._shownIndex = evt.currentTarget.dataset.index * 1;
    this.$.showImage.open();
  }

  _showImageNext() {
    this._shownIndex = (this._shownIndex + 1) % this.images.length;
  }

  _showImagePrev() {
    const l = this.images.length;
    this._shownIndex = (this._shownIndex - 1 + l) % l;
  }
}
customElements.define(MrImageCarousel.is, MrImageCarousel);
