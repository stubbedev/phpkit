<?php

namespace Answering;

function reads(): int
{
    Base::$name = 'name';
    Base::$count = 2;
    Base::runs();

    return \strlen(Base::$name) + (Base::$count === 2 ? 1 : 0);
}
