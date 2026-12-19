<?php

const GLOBAL_LIMIT = 5;

foreach (['LOOP_ONE' => 1, 'LOOP_TWO' => 2] as $name => $value) {
    define($name, $value);
}
