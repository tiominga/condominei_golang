document.querySelectorAll('.toast').forEach(el => {
    const toast = new bootstrap.Toast(el, {
        delay: 8000
    });    
    toast.show();
});
