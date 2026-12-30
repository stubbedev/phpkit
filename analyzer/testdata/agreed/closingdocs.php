<?php

namespace ClosingDocs;

final class Section
{
    public string $name = '';
}

/** @var Section $section */
/** @var Section */
?>
<p><?= $section->nome ?></p>
<?php /** @var Section $late */ ?>
<?= $late->nome ?>
<?php
function ended(bool $b, mixed $inner): void
{
    if ($b) {
        echo 1;
        /** @var Section $inner */
    } else {
        return;
    }
    echo $inner->nome;
}
