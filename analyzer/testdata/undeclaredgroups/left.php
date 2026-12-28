<?php

namespace Undeclared\Groups;

function leftAsks()
{
    $turned = turnsLeft(1, 'words', 3);
    $wrapped = wrapsIn(1.5, 3);
    $kept = keepsLeft(1.5, 2)();
    $only = onlyLeft(1);
}
