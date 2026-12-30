<?php

namespace App;

use Cake\ORM\Entity;

final class Article extends Entity
{
    protected function _getFullTitle(): string
    {
        return '';
    }
}
