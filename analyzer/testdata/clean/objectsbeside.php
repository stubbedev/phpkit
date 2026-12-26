<?php

class Holder
{
}

function beside(object $o, Countable $c, bool $b): string
{
    if ($b) {
        if ($o instanceof Holder) {
            return 'early';
        }
        $x = $o;
    } else {
        $x = $c;
    }
    if ($x instanceof Holder) {
        return 'holder';
    }
    return 'other';
}

function besideMixed(mixed $o, Countable $c, bool $b): string
{
    if ($b) {
        if ($o instanceof Holder) {
            return 'early';
        }
        $x = $o;
    } else {
        $x = $c;
    }
    if ($x instanceof Holder) {
        return 'holder';
    }
    return 'other';
}
