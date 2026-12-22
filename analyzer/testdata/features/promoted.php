<?php

namespace Features\Promotion;

use function PHPStan\dumpType;

class Promoted
{
    public function __construct(
        public int $id,
        protected ?string $label = null,
        private readonly array $tags = [],
        public readonly \DateTimeInterface $at = new \DateTimeImmutable(),
        int $plain = 0,
    ) {
        dumpType($this->id);
        dumpType($this->label);
        dumpType($plain);
        dumpType($this->plain);
    }

    /** @return array<mixed> */
    public function tags(): array
    {
        dumpType($this->tags);

        return $this->tags;
    }
}

class PromotedDocs
{
    /** @param list<int> $ids */
    public function __construct(
        public array $ids,
        /** @var array<string, bool> */
        public array $flags,
        public string $bad = 5,
    ) {
    }
}
function promoted(): void
{
    $p = new Promoted(1);
    dumpType($p->id);
    dumpType($p->at);
    $p->label;
    $p->id = 'x';
    new Promoted('x');
    new Promoted();
    $p->at = new \DateTime();
    $d = new PromotedDocs([1], ['a' => true]);
    dumpType($d->ids);
    dumpType($d->flags);
    $d->ids = ['a'];
}
