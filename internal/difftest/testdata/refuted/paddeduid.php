<?php

$padded = sprintf('%02s%04s', '', '');

return strtr($padded, 'ab', 'cd') !== ''
    && substr_replace('', '-', 23, 0) !== ''
    && hex2bin($padded) !== '';
