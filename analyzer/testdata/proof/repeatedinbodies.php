<?php

namespace Proof\RepeatedInBodies;

function declares(): void
{
    class Late
    {
    }
    function taken(): void
    {
    }
    interface Own
    {
    }
}

class Late
{
    public function method(): void
    {
        function TAKEN(): void
        {
        }
    }
}

function taken(): void
{
}

function guarded(): void
{
    if (!function_exists('Proof\RepeatedInBodies\taken')) {
        function taken(): void
        {
        }
    }
    if (class_exists('Proof\RepeatedInBodies\Late')) {
        return;
    }
    class Late
    {
    }
}

function other(): void
{
    interface Own
    {
    }
}
