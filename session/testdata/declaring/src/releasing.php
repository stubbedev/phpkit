<?php

namespace Shape;

function releasing(Drawer $given)
{
    $meter = new Meter();
    $meter->run();
    $meter = null;
    $given = new Sample();
    $held = [new Tagged()];

    return 1;
}
