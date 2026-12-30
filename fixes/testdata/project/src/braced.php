<?php

namespace One {
    echo new DateTime() < 1;
}

namespace Two {
    use App\Text\Missing;

    echo new DateTime() < 1, Missing::class;
}
