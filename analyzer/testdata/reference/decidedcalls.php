<?php

namespace Decidedcalls;

class Offsets
{
    /** @var array<class-string, array{int, int}> */
    protected array $map = [\stdClass::class => [1, 2]];

    public function read(?string $p): int
    {
        return $this->map[$p][1];
    }

    /** @return array{0: int, 1: int} */
    public function first(string $j): array
    {
        $s = explode('n', $j);
        $f = $s[0] ?? null;

        return [$f === null ? 1 : 2, 1];
    }

    /** @param list<string> $l */
    public function maybe(array $l): ?string
    {
        return $l[0] ?? null;
    }
}

function lengths(string $v): int
{
    if (in_array($v, ['of', 'the', 'a'], true) && mb_strlen($v) <= 3) {
        return 1;
    }
    if (in_array($v, ['æ', 'øå'], true) && mb_strlen($v) > 2) {
        return 2;
    }
    if (in_array($v, ['æ', 'øå'], true) && mb_strlen($v, '8bit') > 2) {
        return 3;
    }

    return 0;
}

/** @param 'a'|'b' $t */
function asserted(string $t, int $i): int
{
    assert($i > 1);
    assert($i > 0);
    assert(true);
    assert(1 === 2);
    if ($t === 'a') {
        return 1;
    } elseif ($t === 'b') {
        return 2;
    }
    assert(false);
}

/** @param resource $r */
function resources($r, \Exception $o): int
{
    if (!is_resource($r)) {
        return 0;
    }
    try {
        return $o->getLine();
    } finally {
        if (is_resource($r)) {
            fclose($r);
        }
        if (is_resource($r)) {
            fclose($r);
        }
    }
}

/** @param array<int> $c */
function counts(array $c): int
{
    if (count($c) === 1) {
        return 1;
    }
    if (count($c) > 0) {
        if (count($c) > 1) {
            return 2;
        }
    }
    if (count($c) !== 5 && count($c) >= 5) {
        return count($c) > 5 ? 3 : 4;
    }

    return 0;
}
