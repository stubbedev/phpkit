<?php

namespace Undeclared\Groups;

function givenAsks()
{
    $given = given(1);
    $filled = (new Filled())->fill(2);
}
