// Jest DOM matchers (toBeInTheDocument, toHaveTextContent, ...)
import '@testing-library/jest-dom';

// react-router v7 relies on TextEncoder/TextDecoder which jsdom does not expose
// in the Jest 27 environment used by react-scripts 5.
import { TextEncoder, TextDecoder } from 'util';

if (typeof global.TextEncoder === 'undefined') {
    global.TextEncoder = TextEncoder;
}
if (typeof global.TextDecoder === 'undefined') {
    global.TextDecoder = TextDecoder;
}
