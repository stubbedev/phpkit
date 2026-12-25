<?php
namespace Strict\Repeatedconditions;
/** @return list<string> */ function parts(string $f): array { return [$f]; }
/** @param array<string, string> $data
 * @param list<string> $names */
function rules(array $names, array $data): void { foreach ($names as $field) { if (str_contains($field, '*')) { $found = parts($field); $values = $found; } else { $values = $data[$field] ?? null; } if ($values === []) { continue; } if (str_contains($field, '*')) { foreach ($values as $d => $v) { if (array_key_exists($d, $found)) { echo 1; } } } } }
