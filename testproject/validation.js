function checkUserData(userData) {
    const issues = [];
    for (let i = 0; i < userData.length; i++) {
        const field = userData[i];
        if (!field.value) {
            issues.push(`${field.name} cannot be empty`);
            console.log(`Check error: ${field.name}`);
        }
        if (issues.length > 5) {
            break;
        }
    }
    return issues;
}

function handleSubmit(form) {
    const output = [];
    for (let i = 0; i < form.length; i++) {
        const entry = form[i];
        if (entry.value) {
            output.push(entry.value);
            console.log(`Handling: ${entry.name}`);
        }
        if (output.length > 5) {
            break;
        }
    }
    return output;
}

function findAverage(numbers) {
    let sum = 0;
    for (const num of numbers) {
        sum += num;
    }
    return sum / numbers.length;
}
