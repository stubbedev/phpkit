<?php

namespace Natives\Matched;

class Holder
{
    /** @var int<1, 5> */
    public int $size = 1;

    /** @var list<string> */
    public array $names = [];

    public ?Holder $next = null;

    /** @var non-empty-string */
    public string $label = 'a' {
        set(string $given) {
            seen($given);
            $this->label = $given === '' ? 'b' : $given;
        }
    }
}

function seen(mixed $v): void
{
    echo gettype($v);
}

/**
 * @param 'a'|'b'      $key
 * @param int<1, 9>    $number
 * @param list<string> $list
 * @param positive-int|null $maybe
 */
function matched(string $key, int $number, array $list, ?int $maybe, bool $b, Holder $h): void
{
    $a = match ($key) {
        'a' => $number,
        'b' => 1,
    };
    seen($a);
    $c = match (true) {
        $b => $list,
        default => null,
    };
    seen($c);
    $d = match ($maybe) {
        null => 0,
        default => $maybe,
    };
    seen($d);
    $e = match ($number) {
        1, 2 => 'low',
        default => $key,
    };
    seen($e);
    $f = match ($key) {
        'a', 'b' => 1,
        default => 'other',
    };
    seen($f);
    $g = match ($b) {
        true => 1,
        false => 'x',
    };
    seen($g);
    $h->names['k'] = $key;
    seen($h->names);
    $h->names = $list;
    seen($h->names);
    seen($h->next?->size);
    if ($h->next?->size === 3) {
        seen($h->next->size);
        seen($h->next?->size);
    }
    if ($h->next?->label !== null) {
        seen($h->next);
        seen($h->next->label);
    }
    $o = (object) ['a' => $number];
    seen($o);
    $p = clone $h;
    seen($p);
    $n = $number;
    ++$n;
    seen($n);
    $s = "x$key";
    seen($s);
}
