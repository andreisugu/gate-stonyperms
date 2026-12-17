package stonyperms

// Version is the StonyPerms product version. It is one number for the whole family, shared
// with stonyperms-pumpkin and stonyperms-java, and it mirrors the VERSION file at the
// repository root: version_test.go fails when the two disagree, so edit both together and
// edit the other two repositories' VERSION files in the same change set.
//
// This is the product version, not a data contract. The HTTP contract carries its own
// number in api.SchemaVersion and the config file carries its own in CurrentConfigVersion;
// neither follows this one. See docs/versioning.md.
const Version = "0.4.0"
