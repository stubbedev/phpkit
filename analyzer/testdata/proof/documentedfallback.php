<?php
namespace DocumentedFallback;

/** @param int $x */
function text($x): int { return $x ?? 'text'; }

/** @param int $x */
function nothing($x): int { return $x ?? null; }

/** @param int $x */
function passed($x): int { return intdiv($x ?? 'text', 2); }

/** @param array{a: int} $x */
function item(array $x): int { return $x['a'] ?? 'text'; }

/** @param int $x */
function assigned($x): int { $x ??= 'text'; return $x; }

/** @param int $x */
function fitting($x): int { return $x ?? 5; }

function native(int $x): int { return $x ?? 'text'; }

function certain(): int { $x = 5; return $x ?? 'text'; }
