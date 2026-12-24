<?php

function seekOption(): int
{
    return \defined('CURLOPT_SEEKFUNCTION') ? (int) \constant('CURLOPT_SEEKFUNCTION') : 0;
}
