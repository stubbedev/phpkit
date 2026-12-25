<?php

use Illuminate\Support\Collection;

return (new Collection([1.5, 1.5, 2]))->mode() === [1.5]
    && (new Collection(['a', 'a', 'b']))->mode() === ['a']
    && (new Collection([1, 1, 2]))->mode() === [1];
