<?php

namespace ToolPragmas;

function lines(): void
{
    echo $a; // @phpstan-ignore variable.undefined
    // @phpstan-ignore-next-line
    echo $b;
    // @mago-expect analysis:undefined-variable
    echo $c;
    /** @psalm-suppress UndefinedVariable */
    echo $d;
}
