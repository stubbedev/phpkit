<?php

namespace Unloaded;

function caller(Overridable $given)
{
    return $given->value();
}
