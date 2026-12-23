<?php

namespace Narrowedbounds;

final class Nothing
{
}

function show(Nothing $type): void
{
}

/** @template K of array-key */
class B
{
    /** @param K $o
     * @param int|string $p */
    public function a(mixed $o, $p): void
    {
        if (is_int($o) || is_string($o)) {
            echo 1;
        }
        if (is_int($p) || is_string($p)) {
            echo 1;
        }
        if (is_int($o)) {
            show($o);
        } else {
            show($o);
        }
        if ($o === 1) {
            show($o);
        } else {
            show($o);
        }
        if ($o) {
            show($o);
        } else {
            show($o);
        }
    }

    /** @template T of int|null
     * @param T $x
     * @template O of \DateTime|\DateTimeImmutable|null
     * @param O $d */
    public function c($x, $d): void
    {
        if ($x === null) {
            show($x);
        } else {
            show($x);
        }
        if ($d) {
            show($d);
            if ($d instanceof \DateTime) {
                show($d);
            } else {
                show($d);
            }
        } else {
            show($d);
        }
    }
}
