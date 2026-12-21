document.querySelectorAll('.toast').forEach(el => {
    bootstrap.Toast.getOrCreateInstance(el, { delay: 8000 }).show();
});
