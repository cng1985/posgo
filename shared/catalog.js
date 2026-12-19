export function pic(n) {
  return n
    ? {
        backgroundImage: "url('/catalog.png')",
        backgroundPosition:
          (((n - 1) % 4) * 100) / 3 +
          "% " +
          (Math.floor((n - 1) / 4) * 100) / 3 +
          "%",
      }
    : { background: "none" };
}
