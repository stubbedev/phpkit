<?php

namespace App\EndedChains;

final class Step
{
    public ?Step $next = null;
    public string $name = '';
    /** @var array<string, int> */
    public array $names = [];

    public function same(): Step
    {
        return $this;
    }

    public function touch(string $name): string
    {
        return $name;
    }
}

function ended(?Step $step): ?string
{
    return ($step?->same())?->name;
}

function endedFetch(?Step $step): ?Step
{
    return ($step?->same()->same())?->next;
}

function argument(?Step $step): ?string
{
    return $step?->touch($step->name);
}

function laterArgument(?Step $step): ?string
{
    return $step?->same()->touch($step->name);
}

function laterFetch(?Step $step): ?string
{
    return $step?->next?->touch($step->name . $step->next->name);
}

/** @param array<string, int> $names */
function inDimension(?Step $step, array $names): mixed
{
    return $step?->same()->names[$step->name] ?? $names;
}

/** @return Step|null */
function unknownAfter(?Step $step): ?Step
{
    echo $step?->touch($step->name);

    return $step;
}
