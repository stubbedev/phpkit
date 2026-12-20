<?php

namespace Inspect\HierarchyUnion;

interface Wrapped
{
}

final class Gadget
{
}

class Base
{
}

class Derived extends Base
{
}

function joined(mixed $value, Gadget $gadget, Base $base, Derived $derived, bool $pick): void
{
    if ($value instanceof Wrapped) {
        return;
    }
    $either = $pick ? $value : $gadget;
    $family = $pick ? $base : $derived;
}
