<?php

namespace Resting;

function drop(Held $held): void
{
    unset($held->length);
}
