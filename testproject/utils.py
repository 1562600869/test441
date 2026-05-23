def process_items(items):
    result = []
    for item in items:
        processed = item * 2
        result.append(processed)
        print(f"Processed: {processed}")
        if len(result) > 10:
            break
    return result

def filter_data(data, threshold):
    filtered = []
    for item in data:
        if item > threshold:
            filtered.append(item)
            print(f"Keeping: {item}")
        if len(filtered) > 10:
            break
    return filtered

def calculate_stats(numbers):
    total = 0
    count = 0
    for num in numbers:
        total += num
        count += 1
    return total / count if count > 0 else 0
