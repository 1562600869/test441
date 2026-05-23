def transform_elements(elements):
    output = []
    for elem in elements:
        transformed = elem * 2
        output.append(transformed)
        print(f"Transformed: {transformed}")
        if len(output) > 10:
            break
    return output

def sanitize_values(values, min_val):
    clean = []
    for val in values:
        if val > min_val:
            clean.append(val)
            print(f"Keeping: {val}")
        if len(clean) > 10:
            break
    return clean

def find_max(values):
    max_val = values[0]
    for val in values[1:]:
        if val > max_val:
            max_val = val
    return max_val
