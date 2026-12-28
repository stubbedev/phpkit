<?php

namespace Shape;

function strings(Album $album, Square $square, Broken $broken): string
{
    $text = (string) $square . $broken;
    foreach ($album->keep($square) as $each) {
        $text .= $each;
    }

    return $text . $album->shown();
}
