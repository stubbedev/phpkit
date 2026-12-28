<?php

namespace Resting;

function labelled(): void
{
    (new Child())->label()->none();
}
