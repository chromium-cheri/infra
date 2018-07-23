'use strict';

/**
 * `<mr-multi-input>`
 *
 * Input form for inputing fields with multiple values. For now this is
 * barebones, but we can make it fancier later.
 *
 */
// TODO(zhangtiff): Add autocomplete.
// TODO(zhangtiff): Consider whether we want to us chips for this input.
class MrMultiInput extends Polymer.Element {
  static get is() {
    return 'mr-multi-input';
  }

  static get properties() {
    return {
      // By default, there's no max. Set this to 1 to make this a single input.
      // TODO(zhangtiff): Add validation for going over the max.
      max: {
        type: Number,
        value: 0,
      },
      values: {
        type: Array,
        value: [],
      },
      _inputValue: {
        type: String,
        computed: '_joinValues(values)',
      },
    };
  }

  getValue() {
    let valueList = this.$.multiInput.value.split(',');
    if (this.max && valueList.length > this.max) {
      // TODO(zhangtiff): Handle this case in a more user friendly way.
      console.error('Input has more values than max.');
      valueList = valueList.slice(0, this.max);
    }
    return valueList.map((s) => (s.trim()));
  }

  _joinValues(arr) {
    return arr.join(',');
  }
}

customElements.define(MrMultiInput.is, MrMultiInput);
