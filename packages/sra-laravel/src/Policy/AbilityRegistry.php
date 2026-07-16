<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Policy;

/**
 * Registry for ability metadata declared on policy classes.
 */
final class AbilityRegistry
{
    /** @var string[] */
    private array $abilities = [];

    /** @var string[] */
    private array $listableAbilities = [];

    /** @var string[] */
    private array $subjectListableAbilities = [];

    /**
     * @param  string[]  $abilities
     */
    public function registerAbilities(array $abilities): void
    {
        $this->abilities = array_values(array_unique(array_merge($this->abilities, $abilities)));
    }

    /**
     * @param  string[]  $abilities
     */
    public function registerListableAbilities(array $abilities): void
    {
        $this->listableAbilities = array_values(array_unique(array_merge($this->listableAbilities, $abilities)));
    }

    /**
     * @param  string[]  $abilities
     */
    public function registerSubjectListableAbilities(array $abilities): void
    {
        $this->subjectListableAbilities = array_values(array_unique(
            array_merge($this->subjectListableAbilities, $abilities)
        ));
    }

    /**
     * @return string[]
     */
    public function abilities(): array
    {
        return $this->abilities;
    }

    /**
     * @return string[]
     */
    public function listableAbilities(): array
    {
        return $this->listableAbilities;
    }

    /**
     * @return string[]
     */
    public function subjectListableAbilities(): array
    {
        return $this->subjectListableAbilities;
    }
}
