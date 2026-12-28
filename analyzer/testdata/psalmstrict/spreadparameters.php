<?php

declare(strict_types=1);

namespace SpreadParameters;

/**
 * @param $name
 * @param int $size
 * @param mixed $value
 */
function spread(
    $name,
    $size,
    $value,
    string $native,
    $bare = null
): string {
    return gettype($name) . gettype($value) . gettype($bare) . $native . (string) $size;
}
