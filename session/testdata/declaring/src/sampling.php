<?php

namespace Shape;

function sampling()
{
    $sample = new Sample();

    return [$sample->area(), $sample->held(), $sample->plain(), constants()];
}
