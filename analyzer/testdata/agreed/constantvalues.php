<?php
namespace Agreed\Constantvalues;
defined('CV_DEBUG') || define('CV_DEBUG', false);
defined('CV_NAME') or define('CV_NAME', 'a');
if (!defined('CV_LIMIT')) { define('CV_LIMIT', 10); }
if (PHP_OS_FAMILY === 'Windows') { define('CV_WINDOWS', true); } else { define('CV_WINDOWS', false); }
define('CV_FIXED', 5);
const PLAIN = 7;
function overridable(): int { if (CV_DEBUG) { return 1; } if (!CV_DEBUG) { return 2; } if (CV_NAME === 'b') { return 3; } if (CV_LIMIT > 20) { return 4; } if (CV_WINDOWS) { return 6; } return 0; }
function fixed(): int { if (CV_FIXED > 20) { return 4; } if (PLAIN === 7) { return 5; } return 0; }
function values(): void { \Agreed\shown(CV_DEBUG); \Agreed\shown(CV_NAME); \Agreed\shown(CV_LIMIT); \Agreed\shown(CV_FIXED); \Agreed\shown(PLAIN); }
class Spread { private const DIRS = ['a' => 1, 'b' => 2]; private const ALL = [...self::DIRS, 'c' => 3];
 public function sum(): int { $n = 0; foreach (self::ALL as $k => $v) { $n += $v; } return $n; }
 /** @return array<string, int> */ public function all(): array { return self::ALL; } }
/** @param 'a'|'b' $u
 * @param array{0: 'x', 1?: 'y'} $o
 * @param list<int> $l */
function joined(string $u, array $o, array $l, string $s): void { \Agreed\shown(implode('|', ['k', 'ki'])); \Agreed\shown(implode(',', [1, true, null, 'a'])); \Agreed\shown(implode([])); \Agreed\shown(implode('-', ['a'])); \Agreed\shown(implode(',', [$u, 'c'])); \Agreed\shown(implode(',', $o)); \Agreed\shown(implode(',', $l)); \Agreed\shown(implode(',', ['a', $s])); \Agreed\shown(implode($s, ['a', 'b'])); \Agreed\shown(implode(array_keys(['k' => 1, 'ki' => 2]))); }
