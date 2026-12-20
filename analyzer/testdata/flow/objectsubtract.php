<?php

namespace App\ObjectSubtract;

final class Widget
{
}

final class Gadget
{
}

interface Shape
{
}

function twice(object $o): string
{
    if ($o instanceof Widget) {
        return 'widget';
    }
    if ($o instanceof Widget) {
        return 'again';
    }
    if ($o instanceof Shape) {
        return 'shape';
    }
    return $o instanceof Gadget ? 'gadget' : 'other';
}

function nullable(?object $o): string
{
    if ($o instanceof Widget) {
        return 'widget';
    }
    return $o instanceof Widget ? 'again' : 'other';
}
