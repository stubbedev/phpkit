<?php

namespace App\MixedSubtract;

final class Widget
{
}

final class Gadget
{
}

function explicit(mixed $m): string
{
    if ($m instanceof Widget) {
        return 'widget';
    }
    if ($m instanceof Widget) {
        return 'again';
    }
    if ($m instanceof Gadget) {
        return 'gadget';
    }
    return 'other';
}

/** @param mixed $m */
function documented($m): string
{
    if ($m instanceof Widget) {
        return 'widget';
    }
    return $m instanceof Widget ? 'again' : 'other';
}

function implicit($m): string
{
    if ($m instanceof Widget) {
        return 'widget';
    }
    return $m instanceof Widget ? 'again' : 'other';
}

function literal(mixed $m): string
{
    if ($m === 'a') {
        return 'a';
    }
    if ($m === 'a') {
        return 'again';
    }
    return $m !== 'a' ? 'other' : 'never';
}
