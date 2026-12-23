<?php

namespace App\Model\Entity;

use Cake\ORM\Entity;

class Article extends Entity
{
    protected function _getTitleUpper(): string
    {
        return strtoupper($this->title);
    }

    protected function _getWords(): int
    {
        return str_word_count($this->title);
    }
}
