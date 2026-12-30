<?php

namespace Clean\MadeItems;

function keysMade(int $number): string
{
    $list = [1, 2];
    foreach ($list as &$item) {
        $item = $number;
    }
    foreach ($list as $_) {
        foreach ($list as $each) {
            $each = &$list['made'];
        }
    }
    foreach ($list as $key => $_) {
        if ($key === 'made') {
            return 'made';
        }
    }

    return '';
}
