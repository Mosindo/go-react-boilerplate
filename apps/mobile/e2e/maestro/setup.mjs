/* eslint-disable no-console */
// Prepares accounts for the Maestro device flow: a fully onboarded test user
// and a partner who already liked them (so liking back creates a match).
// Prints the variables to pass to `maestro test -e ...`.
import { createMember, expectStatus, randomLetters, request, PASSWORD } from "../../scripts/lib/fixtures.mjs";

const suffix = randomLetters(4);
const tester = await createMember({ prefix: "maestro_user", firstName: `Tester ${suffix}`, gender: "woman", interestedIn: ["man"], latitude: 48.8566, longitude: 2.3522, color: [[212, 85, 58], [246, 193, 119]] });
const partner = await createMember({ prefix: "maestro_partner", firstName: `Partner ${suffix}`, gender: "man", interestedIn: ["woman"], latitude: 48.8606, longitude: 2.3376, color: [[46, 74, 98], [201, 123, 99]] });
expectStatus(await request("/likes", { method: "POST", token: partner.token, body: { userId: tester.userId, action: "like" } }), 201, "partner likes tester");

console.log(`TEST_EMAIL=${tester.email}`);
console.log(`TEST_PASSWORD=${PASSWORD}`);
console.log(`PARTNER_NAME=${partner.firstName}`);
