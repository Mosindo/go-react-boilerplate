/* global jest */
// Icon fonts load asynchronously; render a plain placeholder in tests.
jest.mock("@expo/vector-icons", () => {
  const { Text } = require("react-native");
  const Icon = ({ name }) => require("react").createElement(Text, null, name);
  return { Ionicons: Object.assign(Icon, { glyphMap: {} }) };
});
