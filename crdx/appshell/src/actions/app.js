export const INCREMENT_WHALES = 'INCREMENT_WHALES';
export const DECREMENT_WHALES = 'DECREMENT_WHALES';

export const incrementWhales = () => {
  return {
    type: INCREMENT_WHALES
  };
};

export const decrementWhales = () => {
  return {
    type: DECREMENT_WHALES
  };
};