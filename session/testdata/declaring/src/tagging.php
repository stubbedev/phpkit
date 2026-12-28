<?php

namespace Shape;

function tagging(Tagged $tagged)
{
    $made = $tagged->made;
    $area = $tagged->laid->area();
    $counted = $tagged->counted();
    $opened = $tagged->opened();

    return [$made, $area, $counted, $opened, Tagged::cut(2)];
}
