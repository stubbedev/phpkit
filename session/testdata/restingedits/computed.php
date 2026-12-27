<?php

namespace Resting;

function dropNamed(Held $held, string $name): void
{
    unset($held->$name);
}
