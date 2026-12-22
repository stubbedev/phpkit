<?php

namespace Features\Attributes;

use function PHPStan\dumpType;

#[\NonExistent]
#[\Attribute]
class Attr
{
}

#[\Attribute(\Attribute::TARGET_METHOD)]
class OnMethod
{
}

#[OnMethod]
class WrongTarget
{
    #[Attr]
    #[Attr]
    public function repeated(): void
    {
    }

    #[WrongTarget]
    public function notAttribute(): void
    {
    }

    #[\ReturnTypeWillChange]
    public function r(): void
    {
    }
}

function sensitive(#[\SensitiveParameter] string $x): void
{
    dumpType($x);
}

#[\SensitiveParameter]
function wrong(): void
{
}

#[\DelayedTargetValidation]
#[OnMethod]
class Delayed
{
}

class LaterTargets
{
    #[\SensitiveParameter] public int $p = 1;
    #[\NoDiscard] public int $q = 1;
    #[\ReturnTypeWillChange] public int $r = 1;

    #[\AllowDynamicProperties]
    public function m(#[\SensitiveParameter, \SensitiveParameter] int $a): int
    {
        return $a;
    }
}
