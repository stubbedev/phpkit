<?php

namespace Importedcase;

use DomDocument;
use Importedcase\known as K;
use Countable;
use Importedcase\Missing;

class Known
{
}

function made(DomDocument $d, Countable $c, Missing $m): K
{
    return new K();
}
