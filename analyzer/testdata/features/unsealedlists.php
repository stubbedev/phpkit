<?php

namespace Features\UnsealedLists;

use function PHPStan\dumpType;

/**
 * @param list{string, string, ...<string>}|list{int} $pieces
 * @param list{string, ...} $open
 * @param array{0: string, ...<string>} $entries
 */
function keys(array $pieces, array $open, array $entries): void
{
    foreach ($pieces as $at => $piece) { dumpType($at); }
    foreach ($open as $at => $piece) { dumpType($at); }
    foreach ($entries as $at => $piece) { dumpType($at); }
}
