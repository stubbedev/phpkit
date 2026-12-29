<?php

return [
    'list' => ['b'],
    'gone' => 'there',
    'kept' => 'kept',
    'deep' => ['one' => 1, 'two' => ['x' => 1]],
    'drawn' => [random_int(0, 1) ? 'a' : 'b', random_int(2, 3)],
    'from' => config('app.name'),
];
