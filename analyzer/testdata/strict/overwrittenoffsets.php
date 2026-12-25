<?php
namespace Strict\Overwrittenoffsets;
/** @param array<string, mixed> $e */
function overwritten(array $e, string $key): void { if (is_string($e['a'])) { $e[$key] = 1; if (is_string($e['a'])) { echo 1; } $e['b'] = 2; } }
/** @param array<string, mixed> $e */
function besides(array $e): void { if (is_string($e['a'])) { $e['b'] = 1; if (is_string($e["a"])) { echo 1; }; } }
$e = ['a' => 's']; $k = $argv[1] ?? 'a';
if (is_string($e['a'])) { $e[$k] = 1; var_dump($e['a']); }
