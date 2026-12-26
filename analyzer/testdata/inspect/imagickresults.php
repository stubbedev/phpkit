<?php

namespace Inspect\ImagickResults;

function results(\Imagick $image): void
{
    $font = $image->getFont();
    $depth = \Imagick::getQuantumDepth();
}
