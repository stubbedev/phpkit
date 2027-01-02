<?php

namespace App\SkippedArguments;

final class Step
{
    public string $name = '';

    public function same(): Step
    {
        return $this;
    }

    public function touch(string $name): string
    {
        return $name;
    }
}

function after(?Step $step): string
{
    echo $step?->touch($step->name);

    return $step->name;
}

function ownNull(?Step $step, ?Step $other): ?string
{
    return $step?->touch($other->name);
}

function assigned(?Step $step): string
{
    echo $step?->touch($n = 'a');

    return $n;
}

function assignedLater(?Step $step): string
{
    echo $step?->same()->touch($n = 'a');

    return $n;
}

function always(Step $step): string
{
    echo $step?->touch($n = 'a');

    return $n;
}
