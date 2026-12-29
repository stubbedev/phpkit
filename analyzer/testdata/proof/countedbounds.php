<?php
namespace CountedBounds;
/** @param list<string>|false $lines */
function firstBlank(array|false $lines): int
{
    for ($i = 0; $i < \count($lines); ++$i) {
        if ($lines[$i] === '') {
            break;
        }
    }
    return $i;
}
/** @param list<string>|false $lines */
function firstBlankCountedAhead(array|false $lines): int
{
    for ($i = 0; \count($lines) > $i; ++$i) {
        if ($lines[$i] === '') {
            break;
        }
    }
    return $i;
}
/**
 * @param list<string>|null $lines
 * @param int<0, max> $at
 */
function after(?array $lines, int $at): int
{
    return $at < count($lines) ? $at + 1 : 0;
}
