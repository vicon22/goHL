#!/bin/bash

# Скрипт для наполнения базы тестовыми пользователями
# Использование: ./test-users.sh [количество_пользователей]

BASE_URL="${BASE_URL:-http://localhost:8080}"
COUNT="${1:-100}"

echo "=== Наполнение базы тестовыми пользователями ==="
echo "URL: $BASE_URL"
echo "Количество пользователей: $COUNT"
echo ""

# Функция для генерации случайного имени
generate_name() {
    first_names=("Aleksandr" "Aleksey" "Andrey" "Anton" "Artem" "Boris" "Vadim" "Vasiliy" "Viktor" "Vladimir"
                 "Dmitriy" "Yevgeniy" "Ivan" "Igor" "Konstantin")
    last_names=("Ivanov" "Petrov" "Sidorov" "Smirnov" "Kuznetsov" "Popov" "Sokolov" "Lebedev" "Kozlov" "Novikov"
                "Morozov" "Petrov" "Volkov" "Solovyev" "Vasilyev")

    first=${first_names[$RANDOM % ${#first_names[@]}]}
    last=${last_names[$RANDOM % ${#last_names[@]}]}
    echo "$first $last"
}

# Функция для генерации почты
generate_email() {
    local name="$1"
    local domains=("example.com" "test.com" "demo.org" "sample.net" "mail.ru" "gmail.com")
    local domain=${domains[$RANDOM % ${#domains[@]}]}
    local username=$(echo "$name" | tr '[:upper:]' '[:lower:]' | tr ' ' '.')
    echo "${username}@${domain}"
}

success=0
failed=0
start_time=$(date +%s)

# Создание пользователей
for i in $(seq 1 $COUNT); do
    name=$(generate_name)
    email=$(generate_email "$name")
    
    response=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/users" \
        -H "Content-Type: application/json" \
        -d "{\"name\": \"$name\", \"email\": \"$email\"}")
    
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    if [ "$http_code" -eq 201 ] || [ "$http_code" -eq 200 ]; then
        success=$((success + 1))
        if [ $((i % 10)) -eq 0 ]; then
            echo -ne "\rСоздано пользователей: $success/$i"
        fi
    else
        failed=$((failed + 1))
        echo -e "\nОшибка при создании пользователя $i: HTTP $http_code"
        echo "Ответ: $body"
    fi
    
    # Небольшая задержка
    if [ $((i % 50)) -eq 0 ]; then
        sleep 0.1
    fi
done

end_time=$(date +%s)
duration=$((end_time - start_time))

echo ""
echo ""
echo "=== Результаты ==="
echo "Успешно создано: $success"
echo "Ошибок: $failed"

# Проверка общего количества пользователей
echo ""
echo "Проверка общего количества пользователей..."
total=$(curl -s "$BASE_URL/api/users" | grep -o '"id"' | wc -l | tr -d ' ')
echo "Всего пользователей в базе: $total"

