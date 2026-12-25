<?php
namespace CreatedKeys;
function byUnknown(mixed $key): int { $items = null; $items[$key] = 'a'; return count($items); }
/** @param int|list<int> $key */
function byEither(int|array $key): int { $items = null; $items[$key] = 'a'; return count($items); }
function byInt(int $key): int { $items = null; $items[$key] = 'a'; return count($items); }
function byText(string $key): int { $items = null; $items[$key]['a'] = 'a'; return count($items); }
