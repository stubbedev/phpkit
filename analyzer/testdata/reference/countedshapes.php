<?php

namespace CountedShapes;

/**
 * @param list<string> $l
 * @return array{0: string, 1: string, ...}
 */
function open(array $l): array
{
    if (count($l) < 2) {
        throw new \Exception('a');
    }

    return $l;
}

/**
 * @param list<string> $l
 * @return array{string, string}
 */
function closed(array $l): array
{
    if (count($l) < 2) {
        throw new \Exception('a');
    }

    return $l;
}

/** @param array{string, string, ...<string>} $l */
function takes(array $l): void
{
}

/** @param list<string> $l */
function passes(array $l): void
{
    takes($l);
    if (count($l) >= 2) {
        takes($l);
    }
    if (count($l) >= 1) {
        takes($l);
    }
    if (count($l) > 2) {
        array_pop($l);
        takes($l);
        array_pop($l);
        takes($l);
    }
}

/** @param list<string> $l */
function beyond(array $l, int $i): string
{
    if (count($l) >= 2) {
        return $l[5] . $l[1] . $l[$i];
    }

    return '';
}

/** @param list<string> $l */
function many(array $l): string
{
    return count($l) > 200 ? $l[150] : '';
}
