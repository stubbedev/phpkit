<?php

namespace Inspect\AssignedNarrowing;

class Element
{
    public ?Element $next = null;

    public function name(): ?string
    {
        return null;
    }
}

function comparedChains(?Element $element, bool $flag): void
{
    if (null !== $element?->name()) {
        $reached = $element;
    } else {
        $perhaps = $element;
    }
    if ($element?->name() === 'x') {
        $equal = $element;
    }
    if (null === $element?->next) {
        $absent = $element;
    } else {
        $present = $element;
    }
    if ($found = null !== $element?->name() && $flag) {
        $held = $element;
    }
}

function mirroredValues(?Element $element, ?\DateTimeInterface $time): void
{
    if ($kept = $element instanceof Element) {
        $instance = $element;
    }
    if (null === $before = $time) {
        $missing = $time;
    } elseif (0 > $time = $time->format('U')) {
        $formatted = $time;
    }
    if (($element = $element?->next) !== null) {
        $moved = $element;
        $after = $element->next;
    }
}
