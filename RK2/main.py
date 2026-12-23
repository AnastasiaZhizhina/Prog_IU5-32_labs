from dataclasses import dataclass


@dataclass
class Microprocessor:
    id: int
    model: str
    frequency_ghz: float
    computer_id: int


@dataclass
class Computer:
    id: int
    name: str


@dataclass
class Compatibility:
    processor_id: int
    computer_id: int


computers = [
    Computer(1, "ПК Alpha AM4"),
    Computer(2, "ПК Beta LGA1700"),
    Computer(3, "ПК Gamma AM4"),
    Computer(4, "ПК Delta LGA1700"),
]

processors = [
    Microprocessor(1, "AMD Ryzen 5 5600X", 3.7, 1),
    Microprocessor(2, "AMD Ryzen 7 5700X", 3.4, 1),
    Microprocessor(3, "Intel Core i5-12400F", 2.5, 2),
    Microprocessor(4, "Intel Core i7-12700K", 3.6, 3),
]

compatibilities = [
    Compatibility(1, 1),
    Compatibility(1, 3),
    Compatibility(2, 1),
    Compatibility(2, 3),
    Compatibility(3, 2),
    Compatibility(3, 4),
    Compatibility(4, 2),
    Compatibility(4, 4),
]


# Задание Б1
def task_b1(processors, computers):
    computer_by_id = {
        computer.id: computer for computer in computers
    }

    return sorted(
        [
            (
                processor.model,
                computer_by_id[processor.computer_id].name
            )
            for processor in processors
        ],
        key=lambda item: item[0],
    )


# Задание Б2
def task_b2(processors, computers):
    return sorted(
        [
            (
                computer.name,
                sum(
                    processor.computer_id == computer.id
                    for processor in processors
                ),
            )
            for computer in computers
        ],
        key=lambda item: (item[1], item[0]),
    )


# Задание Б3
def task_b3(processors, computers, compatibilities):
    computer_by_id = {
        computer.id: computer for computer in computers
    }

    return {
        processor.model: sorted(
            {
                computer_by_id[link.computer_id].name
                for link in compatibilities
                if link.processor_id == processor.id
            }
        )
        for processor in processors
        if processor.model.endswith("X")
    }


def main():
    print("Б1. Установленные микропроцессоры")
    for model, computer_name in task_b1(processors, computers):
        print(f"{model} — {computer_name}")

    print("\nБ2. Количество микропроцессоров в компьютерах")
    for computer_name, count in task_b2(processors, computers):
        print(f"{computer_name}: {count}")

    print("\nБ3. Модели на X и совместимые компьютеры")
    result = task_b3(processors, computers, compatibilities)

    for model, computer_names in sorted(result.items()):
        print(f"{model}: {', '.join(computer_names)}")


if __name__ == "__main__":
    main()