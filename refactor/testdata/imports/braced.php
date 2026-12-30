<?php

namespace One {
    use DateTimeImmutable;
    use ArrayObject;

    function first(ArrayObject $all): DateTimeImmutable
    {
        return new DateTimeImmutable();
    }
}

namespace Two {
    use Countable;
    use ArrayObject;

    function second(Countable $all): int
    {
        return count($all);
    }
}
