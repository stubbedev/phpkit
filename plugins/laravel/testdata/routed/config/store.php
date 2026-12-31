<?php

return [
    'name' => env('STORE_NAME', 'Store'),
    'tax' => ['rate' => 25],
    'hours' => array_merge(['monday' => 8], []),
    'floors' => ['ground', 'first'],
];
