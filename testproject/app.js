function validateForm(formData) {
    const errors = [];
    for (let i = 0; i < formData.length; i++) {
        const field = formData[i];
        if (!field.value) {
            errors.push(`${field.name} is required`);
            console.log(`Validation error: ${field.name}`);
        }
        if (errors.length > 5) {
            break;
        }
    }
    return errors;
}

function processFormSubmission(data) {
    const result = [];
    for (let i = 0; i < data.length; i++) {
        const item = data[i];
        if (item.value) {
            result.push(item.value);
            console.log(`Processing: ${item.name}`);
        }
        if (result.length > 5) {
            break;
        }
    }
    return result;
}

function calculateTotal(items) {
    let sum = 0;
    for (const item of items) {
        sum += item.price;
    }
    return sum;
}
