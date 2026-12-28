<?php

namespace Undeclared\Groups;

function rightAsks()
{
    $turned = turnsRight(1, 'words', 3);
    $wrapped = wrapsOut(1.5, 3);
    $kept = keepsRight(1.5, 2)();
    $only = onlyRight(1);
}
