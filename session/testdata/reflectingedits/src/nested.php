<?php

namespace Reflecting;

function nested(\Closure $of): object
{
    return new class ($of, 0) extends \ReflectionParameter {
    };
}
