<?php

namespace Agreed\NeverClass;

function neither(\Countable $c): void
{
    if (!$c instanceof \Countable) {
        \Agreed\shown(get_class($c));
    }
}
